package {{ .ResponsePackage }}

type {{ .BigHumpModel }}Response struct{
{{ .ModelStruct }}
}

type {{ .BigHumpModel }}ListResponse struct{
    List []*{{ .BigHumpModel }}Response `json:"list"`
    Total int64 `json:"total"`
}