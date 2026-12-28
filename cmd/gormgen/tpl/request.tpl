package {{ .RequestPackage }}

type {{ .BigHumpModel }}CreateRequest struct{
{{ .ModelStruct }}
}

type {{ .BigHumpModel }}UpdateRequest struct{
{{ .ModelStruct }}
}

type {{ .BigHumpModel }}PatchRequest struct{
    // todo  指针参数
}

type {{ .BigHumpModel }}ListRequest struct{
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
{{ .ModelStruct }}
}

type {{ .BigHumpModel }}DetailRequest struct{
    Id int `json:"id"`
}


type {{ .BigHumpModel }}DeleteRequest struct{
    Id int `json:"id"`
}