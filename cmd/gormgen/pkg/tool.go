// Package tool /**
package gormgen

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode"

	_ "github.com/go-sql-driver/mysql"
)

// InitialToCapital 首字母转大写 蛇形转大写
func InitialToCapital(str string) string {
	var InitialToCapitalStr string

	strRuneSlice := strings.Split(str, "_")
	for _, v := range strRuneSlice {
		strRune := []rune(v)
		for i := 0; i < len(strRune); i++ {
			if i == 0 {
				if strRune[i] >= 97 && strRune[i] <= 122 {
					strRune[i] -= 32
					InitialToCapitalStr += string(strRune[i])
				} else {
					InitialToCapitalStr += string(strRune[i])
				}
			} else {
				InitialToCapitalStr += string(strRune[i])
			}
		}
	}
	return InitialToCapitalStr
}

// PathProcessing 路径处理
func PathProcessing(path string) bool {
	a := strings.Split(path, "/")
	if len(a) >= 2 && a[1] != "" {
		return false
	} else {
		return true
	}
}

// user_name 取user
func GetFirstChunk(str string) string {
	strSlice := strings.Split(str, "_")
	return strings.ToLower(strSlice[0])
}

// 蛇形变小驼峰
func GetSmallHump(s string) string {
	s = InitialToCapital(s)
	return string(unicode.ToLower(rune(s[0]))) + s[1:]
}

// 获取路由路径
func GetRouterPath(s string) string {
	var routerPath string
	strSlice := strings.Split(s, "_")
	for i := 0; i < len(strSlice); i++ {
		if i == 0 {
			routerPath = strings.ToLower(strSlice[i]) + "/"
		} else {
			routerPath += strings.ToLower(strSlice[i]) + "-"
		}
	}
	return strings.TrimRight(strings.TrimRight(routerPath, "/"), "-")
}

// 首字母小写
func FirstCharLower(str string) string {
	return string(str[0])
}

// 得到mysql列表
func GetMysqlRows(table string) (*sql.Rows, error) {

	fieldConn := &sql.Rows{}
	// 连接mysql
	dataSourceName := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", SysConfig.DBUserName, SysConfig.DBPassword, SysConfig.DBIp,
		SysConfig.DBPort, SysConfig.DBName)
	db, err := sql.Open("mysql", dataSourceName)
	if err != nil {
		fmt.Println("连接数据库失败,失败原因是:", err)
		return fieldConn, err
	}

	//获取单个表所有字段
	sqlStr := fmt.Sprintf("select column_name columnName, data_type dataType, column_comment columnComment, column_key columnKey, column_type columnType, extra from information_schema.columns where table_name = '%s' and table_schema =(select database()) order by ordinal_position ", table)
	fieldConn, err = db.Query(sqlStr)
	if err != nil {
		fmt.Println("mysql 获取单个表所有字段 err:", err)
		return fieldConn, err
	}
	return fieldConn, nil

}

// 从mysql得到基础struct
// tagType == 1 gorm  ; tagType == 2 json
// isPointer 是否为指针类型
func GetStructFromMysql(table string, tagType int, isPointer bool) string {

	fieldConn, err := GetMysqlRows(table)
	fmt.Println(fieldConn)
	if err != nil {
		fmt.Println("err:", err)
	}
	defer func() {
		if fieldConn != nil {
			fieldConn.Close()
		}
	}()

	// ----- 拼接生成的struct  start--------
	structStr := ""
	column := Column{}
	for fieldConn.Next() {
		err := fieldConn.Scan(&column.ColumnName, &column.DataType, &column.ColumnComment, &column.ColumnKey, &column.ColumnType, &column.Extra)
		if err != nil {
			fmt.Printf("获取失败,失败原因是:err:%v", err)
			return ""
		}
		structStr += "\t" + InitialToCapital(column.ColumnName)
		fieldType := ""
		if column.DataType == "int" || column.DataType == "tinyint" {

			if column.ColumnName == "create_time" || column.ColumnName == "modify_time" || column.ColumnName == "create_at" || column.ColumnName == "modify_at" || column.ColumnName == "update_at" {
				fieldType = "int64 "
			} else {
				fieldType = "int "
			}
		} else if column.DataType == "bigint" {
			fieldType = "int64 "
		} else if column.DataType == "timestamp" || column.DataType == "date" || column.DataType == "datetime" {
			fieldType = "time.Time "
		} else if column.DataType == "decimal" {
			fieldType = "float64 "
		} else {
			fieldType = "string "
		}
		if isPointer && column.Extra != "auto_increment" {
			structStr += " " + "*" + fieldType
		} else {
			structStr += " " + fieldType
		}

		// 展示gorm
		if tagType == 1 {
			if column.Extra == "auto_increment" {
				structStr += fmt.Sprintf("`gorm:\"column:%s;type:%s;primary_key;autoIncrement\"`", column.ColumnName,
					column.ColumnType)
			} else {
				structStr += fmt.Sprintf("`gorm:\"column:%s;type:%s\"`", column.ColumnName,
					column.ColumnType)
			}
		}
		// 展示json
		if tagType == 2 {
			structStr += fmt.Sprintf("`json:\"%s\"`", column.ColumnName)
		}
		structStr += fmt.Sprintf("//%s\n", column.ColumnComment)
	}
	structStr = strings.Trim(structStr, "\n")
	return structStr
}

// GetEntityToBizStruct
func GetEntityToBizStruct(table string) string {

	fieldConn, err := GetMysqlRows(table)
	if err != nil {
		fmt.Println("err:", err)
	}
	defer func() {
		if fieldConn != nil {
			fieldConn.Close()
		}
	}()

	// ----- 拼接生成的struct  start--------
	structStr := ""
	column := Column{}

	for fieldConn.Next() {
		err := fieldConn.Scan(&column.ColumnName, &column.DataType, &column.ColumnComment, &column.ColumnKey, &column.ColumnType, &column.Extra)
		if err != nil {
			fmt.Printf("获取失败,失败原因是:err:%v", err)
			return ""
		}
		column := InitialToCapital(column.ColumnName)
		structStr += "\tinfo." + column + " = entity." + column + "\n"
	}
	structStr = strings.Trim(structStr, "\n")
	return structStr
}

// GetBizStructToEntity
func GetBizStructToEntity(table string) string {

	fieldConn, err := GetMysqlRows(table)
	if err != nil {
		fmt.Println("err:", err)
	}
	defer func() {
		if fieldConn != nil {
			fieldConn.Close()
		}
	}()

	// ----- 拼接生成的struct  start--------
	structStr := ""
	column := Column{}

	for fieldConn.Next() {
		err := fieldConn.Scan(&column.ColumnName, &column.DataType, &column.ColumnComment, &column.ColumnKey, &column.ColumnType, &column.Extra)
		if err != nil {
			fmt.Printf("获取失败,失败原因是:err:%v", err)
			return ""
		}
		column := InitialToCapital(column.ColumnName)
		structStr += "\tentity." + column + " = info." + column + "\n"
	}
	structStr = strings.Trim(structStr, "\n")
	return structStr
}

// GetRequestStructToBiz
func GetRequestStructToBiz(table string) string {

	fieldConn, err := GetMysqlRows(table)
	if err != nil {
		fmt.Println("err:", err)
	}
	defer func() {
		if fieldConn != nil {
			fieldConn.Close()
		}
	}()

	// ----- 拼接生成的struct  start--------
	structStr := ""
	column := Column{}

	for fieldConn.Next() {
		err := fieldConn.Scan(&column.ColumnName, &column.DataType, &column.ColumnComment, &column.ColumnKey, &column.ColumnType, &column.Extra)
		if err != nil {
			fmt.Printf("获取失败,失败原因是:err:%v", err)
			return ""
		}
		column := InitialToCapital(column.ColumnName)
		structStr += "\tinfo." + column + " = req." + column + "\n"
	}
	structStr = strings.Trim(structStr, "\n")
	return structStr
}

// GetBizStructToResponse
func GetBizStructToResponse(table string) string {

	fieldConn, err := GetMysqlRows(table)
	if err != nil {
		fmt.Println("err:", err)
	}
	defer func() {
		if fieldConn != nil {
			fieldConn.Close()
		}
	}()

	// ----- 拼接生成的struct  start--------
	structStr := ""
	column := Column{}

	for fieldConn.Next() {
		err := fieldConn.Scan(&column.ColumnName, &column.DataType, &column.ColumnComment, &column.ColumnKey, &column.ColumnType, &column.Extra)
		if err != nil {
			fmt.Printf("获取失败,失败原因是:err:%v", err)
			return ""
		}
		column := InitialToCapital(column.ColumnName)
		structStr += "\tres." + column + " = bizInfo." + column + "\n"
	}
	structStr = strings.Trim(structStr, "\n")
	return structStr
}
