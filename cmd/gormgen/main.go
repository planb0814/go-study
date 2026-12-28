package main

import (
	// "database/sql"
	"go-study/cmd/gormgen/command"
	gormgen "go-study/cmd/gormgen/pkg"
	"fmt"
	"os"
	"strings"
)

/**
 * @Description golang实现将数据库表自动转为结构体的小工具（学习笔记）
 * @Author 逗比的老人
 * @Date 2022/12/10 23:34
 **/

func main() {
	//初始化 json初始化
	gormgen.Init()

	//命令行参数校验 并参数赋值
	argsRusult := getInitInputArgs()
	if !argsRusult {
		fmt.Println("input err")
		return
	}

	fmt.Println("table:" + gormgen.SysConfig.Table + " type :" + gormgen.SysConfig.FileType)

	//判断
	switch gormgen.SysConfig.Command {
	case "create":
		command.RunCreate()
	default:
		fmt.Printf("Invalid handler type: %s", gormgen.SysConfig.Command)
	}
	fmt.Println("success")
}

// 默认优先从命令行获取要生成的表名
func getInitInputArgs() bool {
	args := os.Args
	len := len(os.Args)
	//xx.exe create model user -j user_description content,title
	if len < 3 {
		fmt.Println("please input like this  \n create model table")
		return false
	}
	// create 赋值
	gormgen.SysConfig.Command = strings.ToLower(args[1])
	gormgen.SysConfig.FileType = strings.ToLower(args[2])
	//第一个表名判断
	if len >= 4 { //表名
		gormgen.SysConfig.Table = strings.ToLower(args[3])
	}
	//二级命令判断
	if len >= 5 { //
		gormgen.SysConfig.SubCommand = strings.ToLower(args[4])
		if gormgen.SysConfig.SubCommand == "-j" {
			if len < 6 {
				fmt.Println("please input like this  \n create model table -j other_table")
				return false
			}
			gormgen.SysConfig.SubTable = strings.ToLower(args[5])
			gormgen.SysConfig.SubColumns = "content"
			if len >= 7 {
				gormgen.SysConfig.SubColumns = strings.ToLower(args[6])
			}
		}
	}

	return true

}
