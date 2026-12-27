# go-logstat

服务上线后想快速知道错误率多少、哪个路径最热门，翻日志是翻不出来的。

日志统计分析器。解析文本日志，统计错误率、状态码、热门路径。

## 用法

```
go-logstat -f access.log                 # 分析日志
go-logstat -f app.log -status -paths     # 显示状态码和路径
go-logstat -f app.log -hours             # 按小时分布
cat access.log | go-logstat              # 管道输入
```
