package demorequest

type DemoHelloRequest struct {
	Name string `json:"name" form:"name"`
}
