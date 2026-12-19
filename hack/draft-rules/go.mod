module github.com/turfbuild/turf-watcher-aws/hack/draft-rules

go 1.26.0

require github.com/turfbuild/turf-watcher-aws v0.0.0

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudtrail v1.66.1 // indirect
	github.com/aws/smithy-go v1.30.1 // indirect
)

replace github.com/turfbuild/turf-watcher-aws => ../..
