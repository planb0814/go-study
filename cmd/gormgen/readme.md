## 定制化脚手架
仅用于初始化,项目特定，不具有通用性

### 当前功能
* 生成model 含有单表id查询、创建方法
```
cd .\cmd\gormgen\
go run main.go create model tableName
```

* 生成biz 含有单表id查询、创建方法
```
 cd .\cmd\gormgen\
 go run main.go create biz tableName
```

### 备注
1. biz目录，目前采用 例如表名： product_price 取 product做biz目录  具有不完全兼容性 可能需要修改
2. 已有文件不覆盖，提醒
3. 未支持连表查询，有设计框架，暂未实现
4. 模板在tpl目录，大家可以自行更改调试