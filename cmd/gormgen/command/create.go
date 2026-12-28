package command

import (
	gormgen "go-study/cmd/gormgen/pkg"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// 用来替换的Struct
type Create struct {
	FileType            string //类型 model biz
	Model               string //表名 蛇形
	SmallHumpModel      string //小驼峰表名
	BigHumpModel        string //大驼峰表名
	SmallFirstChar      string //表名首字母小写
	ModelStruct         string //本身的model
	PatchModelStruct    string //更新部分字段的model定义
	PatchBizStruct      string //更新部分字段的biz定义
	FilePath            string //文件路径
	FileNameFlag        string //文件后面标志 data、biz
	DBConst             string //数据库连接常量名
	ModuleName          string // go module name
	ModelPackage        string //model的通用package
	BizPackage          string
	ServicePackage      string
	ApiPackage          string
	RouterPackage       string
	RequestPackage      string
	ResponsePackage     string
	RouterPath          string
	EntityToBizStruct   string //entity 转换为biz的struct
	BizStructToEntity   string //biz的struct 转换为 entity
	BizStructToResponse string //biz的struct 转换为 response
	RequestStructToBiz  string //request的struct 转换为 biz

}

// 初始化赋值
func NewCreate(table string) *Create {
	return &Create{
		Model:          table,
		BigHumpModel:   gormgen.InitialToCapital(table),
		SmallHumpModel: gormgen.GetSmallHump(table),
		SmallFirstChar: gormgen.FirstCharLower(table),
		DBConst:        gormgen.SysConfig.DBConst,
		ModuleName:     gormgen.SysConfig.ModuleName,
		RouterPath:     gormgen.GetRouterPath(table),
	}
}

const Model = "model"
const BIZ = "biz"
const SERVICE = "service"
const API = "api"
const ROUTER = "router"
const ALL = "all"
const Request = "request"
const Response = "response"
const Router = "router"

// 运行创建
func RunCreate() {

	table := gormgen.SysConfig.Table
	//初始化 相同配置
	c := NewCreate(table)
	// set package
	c.ModelPackage = gormgen.GetFirstChunk(table) + Model
	c.BizPackage = gormgen.GetFirstChunk(table) + BIZ
	c.ServicePackage = gormgen.GetFirstChunk(table) + SERVICE
	c.ApiPackage = gormgen.GetFirstChunk(table) + API

	fmt.Println(c)
	c.FileType = gormgen.SysConfig.FileType
	switch c.FileType {
	case Model:
		c.setModelSetting(table)
		c.genFile()
	case BIZ:
		c.setBizSetting(table)
		c.genFile()
	case SERVICE:
		// 生成request and response
		fmt.Println("生成request response......")
		c.setRequestSetting(table)
		c.genFile()
		c.setResponseSetting(table)
		c.genFile()
		fmt.Println("生成service......")
		c.setServiceSetting(table)
		c.genFile()
	case API:
		c.setApiSetting(table)
		c.genFile()
	case Router:
		c.setRouterSetting(table)
		c.genFile()
	case ALL:

		fmt.Println("生成model......")
		c.setModelSetting(table)
		c.genFile()

		fmt.Println("生成biz......")
		c.setBizSetting(table)
		c.genFile()

		// 生成request and response
		fmt.Println("生成request response......")
		c.setRequestSetting(table)
		c.genFile()
		c.setResponseSetting(table)
		c.genFile()
		fmt.Println("生成service......")
		c.setServiceSetting(table)
		c.genFile()

		fmt.Println("生成api......")
		c.setApiSetting(table)
		c.genFile()

		fmt.Println("生成route......")
		c.setRouterSetting(table)
		c.genFile()
	default:
		log.Fatalf("Invalid handler type: %s", c.FileType)
	}
}

// 设置model个性化设置
func (c *Create) setModelSetting(table string) {
	c.FileType = Model
	c.FileNameFlag = Model
	c.ModelPackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.ModelPath + "/" + c.ModelPackage

	c.ModelStruct = gormgen.GetStructFromMysql(table, 1, false)
	c.PatchModelStruct = gormgen.GetStructFromMysql(table, 1, true)
}

// 设置biz个性化设置
func (c *Create) setBizSetting(table string) {
	c.FileType = BIZ
	c.FileNameFlag = BIZ
	c.BizPackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.BizPath + "/" + c.BizPackage

	c.ModelStruct = gormgen.GetStructFromMysql(table, 2, false)
	c.PatchModelStruct = gormgen.GetStructFromMysql(table, 1, true)
	c.EntityToBizStruct = gormgen.GetEntityToBizStruct(table)
	c.BizStructToEntity = gormgen.GetBizStructToEntity(table)
}

// 设置biz个性化设置
func (c *Create) setServiceSetting(table string) {
	c.FileType = SERVICE
	c.FileNameFlag = SERVICE
	c.ServicePackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.ServicePath + "/" + c.ServicePackage

	c.ModelStruct = gormgen.GetStructFromMysql(table, 2, false)
	c.RequestStructToBiz = gormgen.GetRequestStructToBiz(table)
	c.BizStructToResponse = gormgen.GetBizStructToResponse(table)
}
func (c *Create) setRequestSetting(table string) {
	c.FileType = Request
	c.FileNameFlag = Request
	c.RequestPackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.RequestPath + "/" + gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.ModelStruct = gormgen.GetStructFromMysql(table, 2, false)
}
func (c *Create) setResponseSetting(table string) {
	c.FileType = Response
	c.FileNameFlag = Response
	c.ResponsePackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.ResponsePath + "/" + gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.ModelStruct = gormgen.GetStructFromMysql(table, 2, false)
}

// 设置biz个性化设置
func (c *Create) setApiSetting(table string) {
	c.FileType = API
	c.FileNameFlag = API
	c.ApiPackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.ApiPath + "/" + c.ApiPackage

}

// 设置router个性化设置
func (c *Create) setRouterSetting(table string) {
	c.FileType = ROUTER
	c.FileNameFlag = ROUTER
	c.RouterPackage = gormgen.GetFirstChunk(table) + c.FileNameFlag
	c.FilePath = gormgen.SysConfig.RouterPath + "/" + c.RouterPackage
}

// 文件模板替换
func (c *Create) genFile() {
	filePath := c.FilePath + "/"
	//生成路径判断
	f := createFile(filePath, strings.ToLower(c.Model)+"_"+c.FileNameFlag+".go")
	if f == nil {
		fmt.Printf("warn: file %s%s %s", filePath, strings.ToLower(c.Model)+"_"+c.FileNameFlag+".go", "already exists.\n")
		return
	}
	defer f.Close()
	var t *template.Template
	var err error
	//替换模板
	t, err = template.ParseFiles(fmt.Sprintf("./tpl/%s.tpl", c.FileType))
	if err != nil {
		fmt.Printf("err:%s", err)
	}
	err = t.Execute(f, c)
	if err != nil {
		fmt.Printf("err:%s", err)
	}
}

// 创建文件
func createFile(dirPath string, filename string) *os.File {
	filePath := filepath.Join(dirPath, filename)
	err := os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create dir %s: %v", dirPath, err)
	}
	stat, _ := os.Stat(filePath)
	if stat != nil {
		return nil
	}
	file, err := os.Create(filePath)
	if err != nil {
		log.Fatalf("Failed to create file %s: %v", filePath, err)
	}

	return file
}
