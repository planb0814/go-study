package demoresponse

type DemoHelloResponse struct {
	Message string `json:"message"`
	DbReady bool   `json:"dbReady"`
}
