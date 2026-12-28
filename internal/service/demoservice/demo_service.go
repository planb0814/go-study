package demoservice

import (
	"context"

	"go-study/internal/biz/demobiz"
	"go-study/internal/request/demorequest"
	"go-study/internal/response/demoresponse"
)

type DemoService struct{}

var demoBiz = demobiz.DemoBiz{}

func (s DemoService) Hello(ctx context.Context, req *demorequest.DemoHelloRequest) *demoresponse.DemoHelloResponse {
	message, dbReady := demoBiz.Hello(ctx, req.Name)
	return &demoresponse.DemoHelloResponse{
		Message: message,
		DbReady: dbReady,
	}
}
