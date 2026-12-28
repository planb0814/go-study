// Package Init /**
package gormgen

import (
	//"database_auto_struct/config"
	"fmt"
	"os"

	jsoniter "github.com/json-iterator/go"
)

func Init() {
	//指定对应的json配置文件
	path := "./config.json"
	fmt.Println(path)
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("读取文件失败,失败原因是:", err)
		return
	}
	fmt.Println(string(b))
	err = jsoniter.Unmarshal(b, SysConfig)
	if err != nil {
		fmt.Println("转换失败,失败原因是:", err)
		return
	}
}
