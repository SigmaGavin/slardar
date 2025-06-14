# AIDI-GIN

基于proto的gin脚手架

当前版本支持 xos和linux，后续支持windows

## 依赖

安装 protoc [install]( https://grpc.io/docs/protoc-installation/)

## 使用

`go install gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin@latest`

可执行的aidi-gin 在 `$HOME/go/bin`中，请将此添加到PATH中

## 创建项目

`aidi-gin new --name projectname`

## 项目中的proto编译

`aidi-gin proto`

```bash
NAME:
   aidi-gin proto - Generate api and svc go codes

USAGE:
   aidi-gin proto command [command options] [arguments...]

COMMANDS:
   add  --  Create a proto with template
   api  -- Generate api go code from the `path`
   svc  -- Generate service go code based the `path`

OPTIONS:
   --help, -h  show help
```

具体内容详见 [文档](https://horizonrobotics.feishu.cn/wiki/wikcn9men576wjnDHbOLqSbiBWh)