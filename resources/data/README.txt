sumi 便携模式

exe 旁边有这个 data 目录，sumi 就是便携版：设置与会话写在 data/config 里，
不碰 ~/.config/sumi（Windows 是 %APPDATA%\sumi）。把整个文件夹一起复制到
另一台机器，设置和上次打开的标签就跟着走。

data 里的东西由 sumi 自己建：

  config\sumi.toml           设置
  config\state.json          侧栏与工具窗口
  config\history.json        查找替换历史
  config\last.sumisession    上次打开的标签与光标
  config\locale              mygo 记住的界面语言
  config\window-state.json   mygo 记住的窗口位置与大小

删掉 data 目录，sumi 回到安装版的行为，文件放回用户配置目录。
