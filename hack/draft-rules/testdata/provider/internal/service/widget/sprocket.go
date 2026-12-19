package widget

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/widget"
)

// An ID that AWS assigns: the response of the create has it, and a helper
// deletes.

// @SDKResource("aws_widget_sprocket", name="Sprocket")
// @IdentityAttribute("id")
func resourceSprocket() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceSprocketCreate,
		DeleteWithoutTimeout: resourceSprocketDelete,
	}
}

func resourceSprocketCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	input := widget.CreateSprocketInput{
		Size: aws.Int32(int32(d.Get("size").(int))),
	}
	output, err := conn.CreateSprocket(ctx, &input)
	if err != nil {
		return nil
	}
	d.SetId(aws.ToString(output.Sprocket.SprocketId))
	return nil
}

func resourceSprocketDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	return deleteSprocket(ctx, conn, d.Id())
}

func deleteSprocket(ctx context.Context, conn *widget.Client, id string) diag.Diagnostics {
	input := widget.DeleteSprocketInput{
		SprocketId: aws.String(id),
	}
	_, err := conn.DeleteSprocket(ctx, &input)
	return nil
}

// No identity: its calls are listed as such.

// @SDKResource("aws_widget_doohickey", name="Doohickey")
func resourceDoohickey() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceDoohickeyPut,
	}
}

func resourceDoohickeyPut(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*conns.AWSClient).WidgetClient(ctx)
	_, err := conn.PutDoohickey(ctx, &widget.PutDoohickeyInput{Name: aws.String(d.Get("name").(string))})
	return nil
}
