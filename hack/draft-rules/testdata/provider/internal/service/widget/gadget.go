package widget

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/widget"
)

// A name that the configuration gives: the request has it.

// @SDKResource("aws_widget_gadget", name="Gadget")
// @Tags(identifierAttribute="arn")
// @IdentityAttribute("name")
func resourceGadget() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceGadgetCreate,
		UpdateWithoutTimeout: resourceGadgetUpdate,
		DeleteWithoutTimeout: resourceGadgetDelete,
	}
}

func resourceGadgetCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	name := create.Name(ctx, d.Get(names.AttrName).(string), d.Get("name_prefix").(string))
	input := widget.CreateGadgetInput{
		GadgetName: aws.String(name),
	}
	if v, ok := d.GetOk("description"); ok {
		input.Description = aws.String(v.(string))
	}
	_, err := conn.CreateGadget(ctx, &input)
	if err != nil {
		return nil
	}
	d.SetId(name)
	return nil
}

func resourceGadgetUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	input := widget.UpdateGadgetInput{
		GadgetName: aws.String(d.Id()),
	}
	_, err := conn.UpdateGadget(ctx, &input)
	return nil
}

func resourceGadgetDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	_, err := conn.DeleteGadget(ctx, &widget.DeleteGadgetInput{
		GadgetName: aws.String(d.Id()),
	})
	return nil
}
