package widget

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/widget"
)

func updateTags(ctx context.Context, conn *widget.Client, identifier string, oldTagsMap, newTagsMap any) error {
	if len(removed) > 0 {
		input := widget.UntagResourceInput{
			ResourceArn: aws.String(identifier),
		}
		_, err := conn.UntagResource(ctx, &input)
	}
	if len(updated) > 0 {
		input := widget.TagResourceInput{
			ResourceArn: aws.String(identifier),
		}
		_, err := conn.TagResource(ctx, &input)
	}
	return nil
}
