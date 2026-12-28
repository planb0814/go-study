package demobiz

import (
	"context"
	"strings"

	"go-study/internal/model/demomodel"
)

type DemoBiz struct{}

var demoModel = demomodel.DemoModel{}

func (b DemoBiz) Hello(ctx context.Context, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "go-study"
	}
	return "hello, " + name, demoModel.PingDB(ctx)
}
