package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A source is where the provider takes a value from.
type source struct {
	Kind string   // attr, id, response, or "" for anything else
	Attr string   // kind attr: the attribute
	Op   string   // kind response: the operation whose output it is
	Path []string // kind response: Go field names in the output
}

// A call is one write of a resource's Create, Update or Delete, or of its tags.
type call struct {
	Op     string
	Phase  string            // create, update, delete, tags
	Fields map[string]source // by Go field path in the input, A.B
	Lists  map[string]bool   // field paths that are lists
	// Expanded: the input was filled by AutoFlex from a model, with a prefix
	// for its field names.
	Expanded bool
	Prefix   string
	Model    string // the struct type of the model expanded
}

// A resource is what the provider says of one resource type.
type resource struct {
	Type      string
	Package   string
	File      string
	Framework bool

	Identity    []string // from the annotations
	Optional    []string
	ArnIdentity string // the attribute of an ARN identity
	IDIsArn     bool
	Singleton   bool
	IDFormat    string // @IdAttrFormat
	// IDParts are the attributes that a composite ID joins, in order: from
	// @IdAttrFormat, or from what Create joins into it.
	IDParts  []string
	TagsID   string // @Tags(identifierAttribute=…)
	TagsKind string // @Tags(resourceType=…)
	Global   bool   // @Region(global=true)

	Calls []call
	// Set are what a Create sets in state, by attribute, from where. "" is
	// the ID.
	Set   map[string]source
	Model string // a framework resource's model type
	Notes []string
}

// pkg is a parsed provider package.
type pkg struct {
	name    string
	dir     string
	files   map[string]*ast.File
	funcs   map[string]*ast.FuncDecl
	methods map[string]map[string]*ast.FuncDecl // by receiver type
	structs map[string][]structField
	consts  map[string]string
	ops     map[string]bool // operations that write
	// inputs are a followed helper's parameters that are its caller's
	// input to a call, by name.
	inputs map[string]inputRef
	// current is the resource being read.
	current *resource
	allOps  map[string]bool // every operation of the models
}

type structField struct{ Go, Tag, Embedded string }

type inputRef struct {
	scope *scope
	ident *ast.Ident
}

var (
	resourceAnnotation = regexp.MustCompile(`@(SDK|Framework)Resource\("([a-z0-9_]+)"`)
	identityAttribute  = regexp.MustCompile(`@IdentityAttribute\("([a-z0-9_]+)"(, *optional="true")?`)
	arnIdentity        = regexp.MustCompile(`@ArnIdentity(\("([a-z0-9_]+)")?(.*identityDuplicateAttributes="id")?`)
	tagsAnnotation     = regexp.MustCompile(`@Tags\(identifierAttribute="([a-z0-9_]+)"(, *resourceType="([A-Za-z0-9]+)")?`)
	idAttrFormat       = regexp.MustCompile(`@IdAttrFormat\("([^"]*)"`)
)

// names are the provider's names.Attr… constants.
func loadNames(provider string) map[string]string {
	out := map[string]string{}
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(provider, "names", "attr_consts_gen.go"), nil, 0)
	if err != nil {
		return out
	}
	for name, v := range stringConsts(f) {
		out["names."+name] = v
	}
	return out
}

func stringConsts(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			for i, n := range v.Names {
				if i < len(v.Values) {
					if lit, ok := v.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						out[n.Name], _ = strconv.Unquote(lit.Value)
					}
				}
			}
		}
	}
	return out
}

func parsePackage(provider, name string, names map[string]string) (*pkg, error) {
	dir := filepath.Join(provider, "internal", "service", name)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	p := &pkg{name: name, dir: dir, files: map[string]*ast.File{}, funcs: map[string]*ast.FuncDecl{},
		methods: map[string]map[string]*ast.FuncDecl{}, structs: map[string][]structField{}, consts: map[string]string{}}
	for k, v := range names {
		p.consts[k] = v
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		p.files[n] = f
		for k, v := range stringConsts(f) {
			p.consts[k] = v
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					p.funcs[d.Name.Name] = d
					continue
				}
				recv := typeName(d.Recv.List[0].Type)
				if p.methods[recv] == nil {
					p.methods[recv] = map[string]*ast.FuncDecl{}
				}
				p.methods[recv][d.Name.Name] = d
			case *ast.GenDecl:
				for _, s := range d.Specs {
					ts, ok := s.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					var fields []structField
					for _, fl := range st.Fields.List {
						tag := ""
						if fl.Tag != nil {
							raw, _ := strconv.Unquote(fl.Tag.Value)
							if m := regexp.MustCompile(`tfsdk:"([^"]+)"`).FindStringSubmatch(raw); m != nil {
								tag = m[1]
							}
						}
						if len(fl.Names) == 0 {
							fields = append(fields, structField{Embedded: typeName(fl.Type)})
						}
						for _, n := range fl.Names {
							fields = append(fields, structField{Go: n.Name, Tag: tag})
						}
					}
					p.structs[ts.Name.Name] = fields
				}
			}
		}
	}
	return p, nil
}

// typeName is the name of a type expression, without a pointer, a package or
// type arguments.
func typeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return typeName(e.X)
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.IndexExpr:
		return typeName(e.X)
	case *ast.IndexListExpr:
		return typeName(e.X)
	}
	return ""
}

// resources finds the package's resource types and what they call.
func (p *pkg) resources() []*resource {
	var out []*resource
	for file, f := range p.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Doc == nil {
				continue
			}
			doc := fd.Doc.Text()
			m := resourceAnnotation.FindStringSubmatch(doc)
			if m == nil {
				continue
			}
			r := &resource{Type: m[2], Package: p.name, File: file, Framework: m[1] == "Framework", Set: map[string]source{}}
			for _, line := range strings.Split(doc, "\n") {
				if m := identityAttribute.FindStringSubmatch(line); m != nil {
					r.Identity = append(r.Identity, m[1])
					if m[2] != "" {
						r.Optional = append(r.Optional, m[1])
					}
				}
				if m := arnIdentity.FindStringSubmatch(line); m != nil {
					r.ArnIdentity = "arn"
					if m[2] != "" {
						r.ArnIdentity = m[2]
					}
					r.IDIsArn = m[3] != "" || !r.Framework
				}
				if strings.Contains(line, "@SingletonIdentity") {
					r.Singleton = true
				}
				if m := tagsAnnotation.FindStringSubmatch(line); m != nil {
					r.TagsID, r.TagsKind = m[1], m[3]
				}
				if m := idAttrFormat.FindStringSubmatch(line); m != nil {
					r.IDFormat = m[1]
				}
				if strings.Contains(line, "@Region(global=true)") {
					r.Global = true
				}
			}
			if r.IDFormat != "" {
				for _, m := range regexp.MustCompile(`\{([a-z0-9_]+)\}`).FindAllStringSubmatch(r.IDFormat, -1) {
					r.IDParts = append(r.IDParts, m[1])
				}
			}
			p.current = r
			if r.Framework {
				p.frameworkCalls(r, fd)
			} else {
				p.sdkCalls(r, fd)
			}
			p.tagCalls(r)
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

func (p *pkg) sdkCalls(r *resource, fd *ast.FuncDecl) {
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, _ := kv.Key.(*ast.Ident)
		if key == nil {
			return true
		}
		phase := ""
		switch strings.TrimSuffix(strings.TrimSuffix(key.Name, "WithoutTimeout"), "Context") {
		case "Create":
			phase = "create"
		case "Update":
			phase = "update"
		case "Delete":
			phase = "delete"
		default:
			return true
		}
		switch v := kv.Value.(type) {
		case *ast.Ident:
			if f := p.funcs[v.Name]; f != nil {
				p.analyze(r, phase, f.Type, f.Body, nil, 0)
			}
		case *ast.FuncLit:
			p.analyze(r, phase, v.Type, v.Body, nil, 0)
		}
		return false
	})
}

func (p *pkg) frameworkCalls(r *resource, fd *ast.FuncDecl) {
	// The factory returns &resourceX{…}: the type with the methods.
	typ := ""
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			if name := typeName(lit.Type); p.methods[name]["Create"] != nil || p.methods[name]["Delete"] != nil {
				typ = name
			}
		}
		return typ == ""
	})
	if typ == "" {
		r.Notes = append(r.Notes, "the draft found no resource type with methods")
		return
	}
	for _, method := range []string{"Create", "Update", "Delete"} {
		if f := p.methods[typ][method]; f != nil {
			p.analyze(r, strings.ToLower(method), f.Type, f.Body, nil, 0)
		}
	}
}

// tagCalls follows the package's tag helpers with the identifier that @Tags
// names: updateTags and createTags, and in them the case of the resource's
// kind when they switch on it.
func (p *pkg) tagCalls(r *resource) {
	if r.TagsID == "" {
		return
	}
	for _, n := range []string{"updateTags", "createTags"} {
		f := p.funcs[n]
		if f == nil {
			continue
		}
		env := map[string]source{"identifier": {Kind: "attr", Attr: r.TagsID}}
		var clause []ast.Stmt
		ast.Inspect(f.Body, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok || rootIdent(sw.Tag) != "resourceType" {
				return true
			}
			for _, c := range sw.Body.List {
				cc := c.(*ast.CaseClause)
				for _, v := range cc.List {
					if lit, ok := v.(*ast.BasicLit); ok && lit.Value == strconv.Quote(r.TagsKind) {
						clause = cc.Body
					}
				}
			}
			return false
		})
		if clause == nil {
			p.analyze(r, "tags", f.Type, f.Body, env, 1)
			continue
		}
		block := &ast.BlockStmt{List: clause}
		s := p.newScope(block, env, 1)
		ast.Inspect(block, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := c.Fun.(*ast.Ident); ok && p.funcs[id.Name] != nil {
				h := p.funcs[id.Name]
				bound := map[string]source{}
				i := 0
				for _, field := range h.Type.Params.List {
					for _, pid := range field.Names {
						if i < len(c.Args) {
							bound[pid.Name] = s.eval(c.Args[i], 0)
						}
						i++
					}
				}
				p.analyze(r, "tags", h.Type, h.Body, bound, 1)
			}
			return true
		})
	}
}

// scope is what a function body assigns.
type scope struct {
	p       *pkg
	env     map[string]source // bound parameters
	assigns map[string][]assign
	fields  map[string][]fieldAssign
	types   map[string]string // declared types of variables
	expands map[string][]expand
	depth   int
}

type assign struct {
	pos   token.Pos
	expr  ast.Expr
	index int // of several values of one call
	multi bool
}

type fieldAssign struct {
	pos  token.Pos
	path []string
	expr ast.Expr
}

type expand struct {
	from   ast.Expr
	prefix string
}

func (p *pkg) newScope(body *ast.BlockStmt, env map[string]source, depth int) *scope {
	s := &scope{p: p, env: env, assigns: map[string][]assign{}, fields: map[string][]fieldAssign{},
		types: map[string]string{}, expands: map[string][]expand{}, depth: depth}
	if s.env == nil {
		s.env = map[string]source{}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				var rhs assign
				if len(n.Rhs) == len(n.Lhs) {
					rhs = assign{pos: n.Pos(), expr: n.Rhs[i]}
				} else if len(n.Rhs) == 1 {
					rhs = assign{pos: n.Pos(), expr: n.Rhs[0], index: i, multi: true}
				} else {
					continue
				}
				switch l := lhs.(type) {
				case *ast.Ident:
					s.assigns[l.Name] = append(s.assigns[l.Name], rhs)
					if t := literalType(rhs.expr); t != "" && !rhs.multi {
						s.types[l.Name] = t
					}
				case *ast.SelectorExpr:
					if root, path := selectorPath(l); root != "" {
						s.fields[root] = append(s.fields[root], fieldAssign{n.Pos(), path, rhs.expr})
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range n.Names {
				if n.Type != nil {
					s.types[id.Name] = typeName(n.Type)
				}
				if i < len(n.Values) {
					s.assigns[id.Name] = append(s.assigns[id.Name], assign{pos: n.Pos(), expr: n.Values[i]})
					if t := literalType(n.Values[i]); t != "" {
						s.types[id.Name] = t
					}
				}
			}
		case *ast.CallExpr:
			// flex.Expand(ctx, plan, &input, flex.WithFieldNamePrefix("X"))
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Expand" && len(n.Args) >= 3 {
				if target := rootIdent(n.Args[2]); target != "" {
					e := expand{from: n.Args[1]}
					for _, opt := range n.Args[3:] {
						if c, ok := opt.(*ast.CallExpr); ok && len(c.Args) == 1 {
							if osel, ok := c.Fun.(*ast.SelectorExpr); ok && osel.Sel.Name == "WithFieldNamePrefix" {
								e.prefix = s.constant(c.Args[0])
							}
						}
					}
					s.expands[target] = append(s.expands[target], e)
				}
			}
		}
		return true
	})
	return s
}

func literalType(e ast.Expr) string {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	if lit, ok := e.(*ast.CompositeLit); ok {
		return typeName(lit.Type)
	}
	return ""
}

// selectorPath splits input.A.B into input and [A B].
func selectorPath(e *ast.SelectorExpr) (string, []string) {
	var path []string
	var x ast.Expr = e
	for {
		switch v := x.(type) {
		case *ast.SelectorExpr:
			path = append([]string{v.Sel.Name}, path...)
			x = v.X
		case *ast.Ident:
			return v.Name, path
		case *ast.ParenExpr:
			x = v.X
		case *ast.StarExpr:
			x = v.X
		default:
			return "", nil
		}
	}
}

func rootIdent(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.UnaryExpr:
		return rootIdent(v.X)
	case *ast.Ident:
		return v.Name
	case *ast.ParenExpr:
		return rootIdent(v.X)
	}
	return ""
}

func (s *scope) constant(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			u, _ := strconv.Unquote(v.Value)
			return u
		}
	case *ast.Ident:
		return s.p.consts[v.Name]
	case *ast.SelectorExpr:
		if x, ok := v.X.(*ast.Ident); ok {
			return s.p.consts[x.Name+"."+v.Sel.Name]
		}
	}
	return ""
}

// skipHelper: helpers that do not write, or whose writes are drafted
// elsewhere.
func skipHelper(name string) bool {
	for _, prefix := range []string{"find", "wait", "status", "flatten", "list", "read", "get"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return strings.Contains(name, "Tags") || strings.HasPrefix(name, "expand")
}

// analyze collects the writes of a function body, and follows calls into the
// package's own functions to a depth of one.
func (p *pkg) analyze(r *resource, phase string, typ *ast.FuncType, body *ast.BlockStmt, env map[string]source, depth int) {
	if body == nil {
		return
	}
	s := p.newScope(body, env, depth)
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := c.Fun.(type) {
		case *ast.SelectorExpr:
			op := fun.Sel.Name
			x, _ := fun.X.(*ast.Ident)
			if p.ops[op] && len(c.Args) >= 2 && (x == nil || x.Name != "d") {
				r.Calls = append(r.Calls, s.call(op, phase, c.Args[1]))
			}
			if phase == "create" && fun.Sel.Name == "SetId" && len(c.Args) == 1 {
				if src := s.eval(c.Args[0], 0); src.Kind != "" && r.Set[""].Kind != "response" {
					r.Set[""] = src
				} else if parts := s.joined(c.Args[0]); len(parts) > 1 && r.IDParts == nil {
					r.IDParts = parts
				}
			}
			if phase == "create" && fun.Sel.Name == "Set" && len(c.Args) == 2 {
				if attr := s.constant(c.Args[0]); attr != "" {
					if src := s.eval(c.Args[1], 0); src.Kind != "" && r.Set[attr].Kind != "response" {
						r.Set[attr] = src
					}
				}
			}
			// response.State.SetAttribute(ctx, path.Root("x"), v)
			if phase == "create" && fun.Sel.Name == "SetAttribute" && len(c.Args) == 3 {
				if root, ok := c.Args[1].(*ast.CallExpr); ok && len(root.Args) == 1 {
					if attr := s.constant(root.Args[0]); attr != "" {
						if src := s.eval(c.Args[2], 0); src.Kind == "response" {
							r.Set[attr] = src
						}
					}
				}
			}
			// flex.Flatten(ctx, output.X, &plan)
			if phase == "create" && fun.Sel.Name == "Flatten" && len(c.Args) >= 3 {
				if src := s.eval(c.Args[1], 0); src.Kind == "response" {
					if t := s.types[rootIdent(c.Args[2])]; t != "" {
						r.Model = t
						for _, f := range p.modelFields(t) {
							if _, set := r.Set[f.Tag]; !set {
								r.Set[f.Tag] = source{Kind: "response", Op: src.Op, Path: append(append([]string{}, src.Path...), f.Go)}
							}
						}
					}
				}
			}
		case *ast.Ident:
			if depth == 0 && !skipHelper(fun.Name) {
				if f := p.funcs[fun.Name]; f != nil {
					bound := map[string]source{}
					i := 0
					for _, field := range f.Type.Params.List {
						for _, id := range field.Names {
							if i < len(c.Args) {
								bound[id.Name] = s.eval(c.Args[i], 0)
								if root := rootIdent(c.Args[i]); root != "" && strings.HasSuffix(s.types[root], "Input") {
									p.inputs[id.Name] = inputRef{s, ast.NewIdent(root)}
									p.inputs[id.Name].ident.NamePos = c.Pos()
								}
							}
							i++
						}
					}
					p.analyze(r, phase, f.Type, f.Body, bound, depth+1)
					p.inputs = map[string]inputRef{}
				}
			}
		}
		return true
	})
	if phase == "create" {
		// plan.ID = fwflex.StringToFramework(ctx, output.Id)
		for v, assigns := range s.fields {
			t := s.types[v]
			if t == "" || p.modelFields(t) == nil {
				continue
			}
			r.Model = t
			for _, a := range assigns {
				if len(a.path) != 1 {
					continue
				}
				if tag := p.tag(t, a.path[0]); tag != "" {
					if src := s.eval(a.expr, 0); src.Kind == "response" {
						r.Set[tag] = src
					}
				}
			}
		}
	}
}

// modelFields are a model's fields with tfsdk tags, embedded ones too.
func (p *pkg) modelFields(t string) []structField {
	var out []structField
	for _, f := range p.structs[t] {
		if f.Embedded != "" {
			out = append(out, p.modelFields(f.Embedded)...)
		} else if f.Tag != "" {
			out = append(out, f)
		}
	}
	return out
}

func (p *pkg) tag(t, goField string) string {
	for _, f := range p.modelFields(t) {
		if f.Go == goField {
			return f.Tag
		}
	}
	return ""
}

// call reads the input of a write.
func (s *scope) call(op, phase string, arg ast.Expr) call {
	c := call{Op: op, Phase: phase, Fields: map[string]source{}, Lists: map[string]bool{}}
	if u, ok := arg.(*ast.UnaryExpr); ok {
		arg = u.X
	}
	switch a := arg.(type) {
	case *ast.CompositeLit:
		s.literal(&c, nil, a)
	case *ast.Ident:
		if ref, ok := s.p.inputs[a.Name]; ok && ref.scope != s && len(s.assigns[a.Name]) == 0 {
			return ref.scope.call(op, phase, ref.ident)
		}
		// The input's last assignment before the call, and what is set on it
		// between the two.
		var from token.Pos
		for _, as := range s.nearest(a) {
			from = as.pos
			e := as.expr
			if u, ok := e.(*ast.UnaryExpr); ok {
				e = u.X
			}
			if lit, ok := e.(*ast.CompositeLit); ok {
				s.literal(&c, nil, lit)
			}
		}
		for _, f := range s.fields[a.Name] {
			if f.pos > from && (a.Pos() == token.NoPos || f.pos < a.Pos()) {
				c.Fields[strings.Join(f.path, ".")] = s.eval(f.expr, 0)
			}
		}
		for _, e := range s.expands[a.Name] {
			c.Expanded, c.Prefix = true, e.prefix
			if t := s.types[rootIdent(e.from)]; t != "" {
				if _, isSel := e.from.(*ast.SelectorExpr); !isSel {
					c.Model = t
				}
			}
		}
	}
	return c
}

func (s *scope) literal(c *call, prefix []string, lit *ast.CompositeLit) {
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		path := append(append([]string{}, prefix...), key.Name)
		v := kv.Value
		if u, ok := v.(*ast.UnaryExpr); ok && u.Op == token.AND {
			v = u.X
		}
		if inner, ok := v.(*ast.CompositeLit); ok {
			if _, isArray := inner.Type.(*ast.ArrayType); isArray {
				c.Lists[strings.Join(path, ".")] = true
				for _, el := range inner.Elts {
					if il, ok := el.(*ast.CompositeLit); ok {
						s.literal(c, path, il)
					} else {
						c.Fields[strings.Join(path, ".")] = s.eval(el, 0)
					}
				}
				continue
			}
			s.literal(c, path, inner)
			continue
		}
		c.Fields[strings.Join(path, ".")] = s.eval(kv.Value, 0)
	}
}

// eval says where a value comes from.
func (s *scope) eval(e ast.Expr, depth int) source {
	if depth > 6 || e == nil {
		return source{}
	}
	switch v := e.(type) {
	case *ast.ParenExpr:
		return s.eval(v.X, depth+1)
	case *ast.StarExpr:
		return s.eval(v.X, depth+1)
	case *ast.UnaryExpr:
		return s.eval(v.X, depth+1)
	case *ast.TypeAssertExpr:
		if name := strings.TrimSuffix(typeName(v.Type), "Output"); name != typeName(v.Type) && s.p.ops[name] {
			return source{Kind: "response", Op: name}
		}
		return s.eval(v.X, depth+1)
	case *ast.IndexExpr:
		// parts[1] of a split ID
		if lit, ok := v.Index.(*ast.BasicLit); ok && lit.Kind == token.INT {
			if id, ok := v.X.(*ast.Ident); ok {
				i, _ := strconv.Atoi(lit.Value)
				for _, a := range s.nearest(id) {
					if attr := s.idPart(a.expr, i); attr != "" {
						return source{Kind: "attr", Attr: attr}
					}
				}
			}
		}
		// output.FlowLogIds[0]: the list.
		return s.eval(v.X, depth+1)
	case *ast.Ident:
		if src, ok := s.env[v.Name]; ok {
			return src
		}
		for _, a := range s.nearest(v) {
			if a.multi {
				// role, name, err := rolePolicyParseID(d.Id())
				if attr := s.idPart(a.expr, a.index); attr != "" {
					return source{Kind: "attr", Attr: attr}
				}
				// v, ok := d.GetOk("x"); output, err := conn.Op(…)
				if a.index == 0 {
					if src := s.eval(a.expr, depth+1); src.Kind != "" {
						return src
					}
				}
				continue
			}
			if src := s.eval(a.expr, depth+1); src.Kind != "" {
				return src
			}
		}
		return source{}
	case *ast.CallExpr:
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "Id":
				if len(v.Args) == 0 {
					return source{Kind: "id"}
				}
			case "Get", "GetOk", "GetChange":
				if len(v.Args) == 1 {
					if attr := s.constant(v.Args[0]); attr != "" {
						return source{Kind: "attr", Attr: attr}
					}
				}
			}
			if strings.HasPrefix(sel.Sel.Name, "Value") && len(v.Args) == 0 {
				return s.eval(sel.X, depth+1)
			}
			if s.p.ops[sel.Sel.Name] || s.p.allOps[sel.Sel.Name] {
				return source{Kind: "response", Op: sel.Sel.Name}
			}
		}
		// create.Name(d.Get("name"), d.Get("name_prefix")) and
		// create.NewNameGenerator(create.WithConfiguredName(…), …).Generate():
		// the name that the configuration gives.
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "Name", "NewNameGenerator":
				for _, a := range v.Args {
					if src := s.eval(a, depth+1); src.Kind != "" {
						return src
					}
				}
			case "Generate":
				return s.eval(sel.X, depth+1)
			}
		}
		// aws.String(x), fwflex.StringFromFramework(ctx, x), string(x)
		var args []ast.Expr
		for _, a := range v.Args {
			if id, ok := a.(*ast.Ident); ok && id.Name == "ctx" {
				continue
			}
			args = append(args, a)
		}
		if len(args) == 1 {
			if src := s.eval(args[0], depth+1); src.Kind != "" {
				return src
			}
		}
		// A helper that returns the output of a call it makes.
		op := ""
		ast.Inspect(v, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if sel, ok := c.Fun.(*ast.SelectorExpr); ok && s.p.ops[sel.Sel.Name] && op == "" {
					op = sel.Sel.Name
				}
			}
			if t, ok := n.(*ast.SelectorExpr); ok && op == "" && strings.HasSuffix(t.Sel.Name, "Output") {
				if name := strings.TrimSuffix(t.Sel.Name, "Output"); s.p.ops[name] {
					op = name
				}
			}
			return op == ""
		})
		if op != "" {
			return source{Kind: "response", Op: op}
		}
		return source{}
	case *ast.SelectorExpr:
		base, path := selectorBase(v)
		root := ""
		if id, ok := base.(*ast.Ident); ok {
			root = id.Name
		} else {
			// outputRaw.(*ec2.CreateFlowLogsOutput).FlowLogIds[0]
			if src := s.eval(base, depth+1); src.Kind == "response" {
				return source{Kind: "response", Op: src.Op, Path: append(append([]string{}, src.Path...), path...)}
			}
			return source{}
		}
		if t := s.types[root]; t != "" {
			if tag := s.p.tag(t, path[0]); tag != "" {
				return source{Kind: "attr", Attr: tag}
			}
		}
		if base := s.eval(ast.NewIdent(root), depth+1); base.Kind == "response" {
			return source{Kind: "response", Op: base.Op, Path: append(append([]string{}, base.Path...), path...)}
		}
		// A model whose type the draft did not see declared.
		if len(path) == 1 && (root == "plan" || root == "state" || root == "data" || root == "new" || root == "old" || root == "model") {
			tags := map[string]bool{}
			for t := range s.p.structs {
				if tag := s.p.tag(t, path[0]); tag != "" {
					tags[tag] = true
				}
			}
			if len(tags) == 1 {
				for tag := range tags {
					return source{Kind: "attr", Attr: tag}
				}
			}
		}
	}
	return source{}
}

// nearest are the assignments to a variable, the last before its use first:
// v is assigned again in each of if v, ok := d.GetOk(…).
func (s *scope) nearest(v *ast.Ident) []assign {
	all := s.assigns[v.Name]
	best := -1
	for i, a := range all {
		if a.pos < v.Pos() && (best < 0 || a.pos > all[best].pos) {
			best = i
		}
	}
	if best < 0 {
		return all
	}
	return []assign{all[best]}
}

// idPart is the attribute of the i-th part of a composite ID that a call
// splits: rolePolicyParseID(d.Id()), flex.ExpandResourceId(d.Id(), …).
func (s *scope) idPart(e ast.Expr, i int) string {
	c, ok := e.(*ast.CallExpr)
	r := s.p.current
	if !ok || r == nil || i >= len(r.IDParts) {
		return ""
	}
	for _, a := range c.Args {
		if s.eval(a, 0).Kind == "id" {
			return r.IDParts[i]
		}
	}
	return ""
}

// joined are the attributes, in order, that an expression joins into an ID:
// fmt.Sprintf("%s:%s", role, name), flex.FlattenResourceId([]string{…}, …).
func (s *scope) joined(e ast.Expr) []string {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return nil
	}
	var out []string
	var add func(ast.Expr)
	add = func(a ast.Expr) {
		if lit, ok := a.(*ast.CompositeLit); ok {
			for _, el := range lit.Elts {
				add(el)
			}
			return
		}
		if src := s.eval(a, 0); src.Kind == "attr" {
			out = append(out, src.Attr)
		}
	}
	for _, a := range c.Args {
		add(a)
	}
	return out
}

// selectorBase splits output.Instances[0].InstanceId into output and
// [Instances InstanceId].
func selectorBase(e *ast.SelectorExpr) (ast.Expr, []string) {
	var path []string
	var x ast.Expr = e
	for {
		switch v := x.(type) {
		case *ast.SelectorExpr:
			path = append([]string{v.Sel.Name}, path...)
			x = v.X
		case *ast.IndexExpr:
			x = v.X
		case *ast.ParenExpr:
			x = v.X
		case *ast.StarExpr:
			x = v.X
		default:
			return x, path
		}
	}
}
