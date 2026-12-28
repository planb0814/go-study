// Package config /**
package gormgen

var SysConfig = &sysConfig{}

// 系统配置
type sysConfig struct {
	Port         string `json:"Port"`
	DBUserName   string `json:"DBUserName"`
	DBPassword   string `json:"DBPassword"`
	DBIp         string `json:"DBIp"`
	DBPort       string `json:"DBPort"`
	DBName       string `json:"DBName"`
	Table        string `json:"table"`
	DBConst      string `json:"DBConst"`     //数据库连接常量名
	ModuleName   string `json:"ModuleName"`  // go module name
	ModelPath    string `json:"ModelPath"`   //model路径
	BizPath      string `json:"BizPath"`     //biz路径
	ServicePath  string `json:"ServicePath"` //service路径
	ApiPath      string `json:"ApiPath"`     //api路径
	RouterPath   string `json:"RouterPath"`  //router路径
	RequestPath  string `json:"RequestPath"`
	ResponsePath string `json:"ResponsePath"`

	Command    string `json:"Command"`    //命令 create
	FileType   string `json:"FileType"`   //类型 model、biz
	SubCommand string `json:"SubCommand"` //二级命令 -j：表连接
	SubTable   string `json:"SubTable"`   //二级表命令
	SubColumns string `json:"SubColumns"` //二级列名
}

// DbTable 表类型
type DbTable struct {
	Name string `json:"name"`
}

// Column 数据字段类型
type Column struct {
	ColumnName    string `json:"column_name"`
	DataType      string `json:"data_type"`
	ColumnComment string `json:"column_comment"`
	ColumnKey     string `json:"column_key"`
	ColumnType    string `json:"column_type"`
	Extra         string `json:"extra"`
}
