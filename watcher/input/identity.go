package input

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Identity is the AWS account whose Event history is read.
type Identity struct {
	// Account is its ID.
	Account string
	// Partition is aws, aws-us-gov or aws-cn. It may be empty.
	Partition string
}

// STSAPI is the call that names the watcher's own account. *sts.Client is one.
type STSAPI interface {
	GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
}

// CallerIdentity asks AWS whose credentials these are. It needs no permission.
func CallerIdentity(client STSAPI) func(context.Context) (Identity, error) {
	return func(ctx context.Context) (Identity, error) {
		out, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
		if err != nil {
			return Identity{}, fmt.Errorf("asking AWS which account this is: %w", err)
		}
		who := Identity{Account: aws.ToString(out.Account)}
		if who.Account == "" {
			return Identity{}, errors.New("asking AWS which account this is: the answer names none")
		}
		if p := strings.SplitN(aws.ToString(out.Arn), ":", 3); len(p) == 3 && p[0] == "arn" {
			who.Partition = p[1]
		}
		return who, nil
	}
}
