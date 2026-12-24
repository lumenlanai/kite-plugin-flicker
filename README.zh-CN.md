# 云鸢巡枝插件

[English](README.md)

为一版产品做验收：智能体起草方案、提交截图和记录，你确认方案、逐条复核并定案。

## 连接账号

在云鸢 0.53.0 或更高版本安装「巡枝」插件，登录一次灵澜账号即可。云鸢只申请 `flicker:mcp` 这一项权限。查看直接执行，部分操作每次都会先问你。

## 开发

这是纯远程插件：没有本地程序，也没有界面。打包需要 Make、jq 和 zip。

- `make check` 生成 `dist/flicker-<版本>-any.zip`，运行测试并检查图标。
- 更新工具定义：把服务现在公布的定义替换进 `testdata/tools.json`，再运行 `make schemas`。增删工具还要改 `plugin.json` 和 `manifest_test.go` 里的对照表。

发布工作流可以手动演练：只列出产物及其 SHA-256，不会发布。

## 许可

[Apache-2.0](LICENSE)
