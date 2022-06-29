# 该脚本可用于增量统计新增函数的单元测试覆盖率
## example
### 指定gitlab repo 和 新旧tag，进行ut分析和对比, -d 表示gitlab下的子目录
```bash
sh run.sh  -n v0.3.9 -o v0.1.13 -d . -l golang
```