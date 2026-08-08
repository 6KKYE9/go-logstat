# go-logstat

又是个懒人小工具——把平时手敲最烦的活儿自动化掉。

日志统计分析器。解析文本日志，统计错误率、状态码、热门路径。

## 用法

```
go-logstat -f access.log                 # 分析日志
go-logstat -f app.log -status -paths     # 显示状态码和路径
go-logstat -f app.log -hours             # 按小时分布
cat access.log | go-logstat              # 管道输入
```
