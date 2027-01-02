package app

func init() {
	enText["本地插件包"] = "Local plugin package"
	enText["选择电脑上的 .zip 或 .mdp 插件包，第三方插件也可以，安装前会列出它要的权限"] = "Pick a .zip or .mdp package on this computer, third-party ones included. Its permissions are listed before it installs"
	enText["导入本地 .zip"] = "Import a local .zip"
	enText["导入本地插件"] = "Import a local plugin"
	enText["插件包"] = "Plugin package"
	enText["导入插件失败：%s"] = "Couldn't import the plugin: %s"
	enText["压缩包里没有 manifest.json，不是 MyDouyin 插件"] = "the archive has no manifest.json, so it is not a MyDouyin plugin"
	enText["不是有效的 .zip 压缩包：%s"] = "not a valid .zip archive: %s"
	enText["manifest.json 格式有误：%s"] = "manifest.json is malformed: %s"
	enText["插件 %s 的脚本无法编译：%s"] = "the script of plugin %s does not compile: %s"
	enText["缺少入口脚本 %s：%s"] = "the entry script %s is missing: %s"
}
