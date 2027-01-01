## go-v2ex
一个基于 **Go** 开发的终端版 **V2EX** 客户端。宽屏采用紧凑的单行主题表格，窄屏自动使用双行列表，支持浏览主题和评论、切换节点、刷新重试及本地浏览历史。不配置令牌也能浏览公开内容。


## 安装使用

* 下载最新版本二进制文件

| 系统      | CPU 架构     | 下载链接                                                                                                                    |
|---------|------------|-------------------------------------------------------------------------------------------------------------------------|
| Mac     | amd64      | [go-v2ex-darwin-amd64.tar.gz](https://github.com/seth-shi/go-v2ex/releases/latest/download/go-v2ex-darwin-amd64.tar.gz) |
| Mac     | arm64      | [go-v2ex-darwin-arm64.tar.gz](https://github.com/seth-shi/go-v2ex/releases/latest/download/go-v2ex-darwin-arm64.tar.gz) |
| Linux   | amd64      | [go-v2ex-linux-amd64.tar.gz](https://github.com/seth-shi/go-v2ex/releases/latest/download/go-v2ex-linux-amd64.tar.gz)   |
| Linux   | arm64      | [go-v2ex-linux-arm64.tar.gz](https://github.com/seth-shi/go-v2ex/releases/latest/download/go-v2ex-linux-arm64.tar.gz)   |
| Windows | amd64      | [go-v2ex-windows-amd64.zip](https://github.com/seth-shi/go-v2ex/releases/latest/download/go-v2ex-windows-amd64.zip)     |
| Go      | 直装(免配环境变量) | `go install github.com/seth-shi/go-v2ex/v3@latest`                                                                      |
* 解压压缩包中的二进制文件放到环境变量目录
* 运行 `go-v2ex` 命令即可启动程序。

## 功能特性
- **现代响应式布局**：基于 **Bubble Tea v2** 构建；80 列及以上采用紧凑对齐表格，宽屏（≥126 列）在包含摘要时自动展示右侧预览卡，窄屏自适应切换双行列表；支持 `跟随终端 / 深色 / 浅色` 三档主题
- **一屏式设置中心**：按 `,` 打开设置，支持 **Token 密码掩码与在线验证**、**15 个常用节点空格快选**、**内置 HTTP/SOCKS5 代理热生效**（支持填 `direct` 忽略系统环境变量直连）
- **高效检索与阅读**：列表与历史支持 `/` 实时过滤与 `n` 节点分组速选；详情页支持 `/` 全文搜索高亮、`c` 一键跳至评论区、`f` 只看楼主，以及 `@用户` / `#楼层` 着色
- **终端彩图与 Base64 解码**：详情页按 `r` 支持在终端内直接解码渲染 PNG / JPG / GIF / WebP 图片与 Base64 文本
- **刷新重试与本地历史**：按 `Ctrl+R` 刷新或失败重试；按 `v` 查看、搜索、删除本地阅读历史，已读主题自动降噪标记
- **自动更新与老板键**：按 `u` 检查并安装 GitHub 最新版本；按 `Space` 一键切入老板键伪装界面（`Tab` 切换伪装场景）

## 常用快捷键

| 按键 | 作用 |
| --- | --- |
| `↑` / `↓`、`j` / `k`、`w` / `s` | 选择主题、历史记录，或上下滚动正文 |
| `←` / `→`、`h` / `l`、`a` / `d` | 主题列表上一页/下一页；详情页整页上下翻页 |
| `g` / `G` | 快速跳至列表或文章顶部 / 底部 |
| `n` / `Tab` / `Shift+Tab` | `n` 打开节点分组速选面板（支持 `1-9/0` 直达）；`Tab` 循环切换节点 |
| `/` | 主题列表与历史页实时过滤；详情页全文搜索高亮（`n` / `N` 跳转） |
| `Enter` | 打开主题；详情页加载下一页评论 |
| `c` / `f` | 详情页：`c` 在正文顶部与评论区之间往返；`f` 切换“只看楼主” |
| `r` | 详情页解码渲染图片（PNG/JPG/GIF/WebP）和 Base64 |
| `Ctrl+R` | 在主题、详情或历史页刷新 / 失败重试 |
| `v` / `x` / `Ctrl+D` | `v` 打开本地浏览历史；历史页按 `x` 删除单条、连按两次 `Ctrl+D` 清空 |
| `,` / `` ` `` | 打开单屏偏好设置（支持 `Ctrl+S` 保存、`Ctrl+H` 显隐令牌、`Ctrl+Y` 验证令牌） |
| `F1` | 详情页用浏览器打开原帖；设置页打开本地配置文件 |
| `?` | 打开 / 关闭快捷键帮助面板 |
| `q` / `Esc` | 关闭当前搜索/弹窗或返回上一页；在首页退出程序 |
| `Ctrl+C` | 任意位置立即退出程序 |
| `Space` | 老板键（在老板键内按 `Tab` 可切换伪装场景；在设置页内用于勾选节点） |
| `=` | 切换底部状态栏显示模式 |
| `u` | 检查并安装应用更新 |

### 本地浏览历史

主题成功打开后才会记录历史。历史按最近访问排序，相同主题再次打开会移到顶部，最多保存 200 条。

历史保存在用户目录的 `.go-v2ex-history.json`，与令牌配置文件分开，仅记录主题标题、链接、作者、节点和访问时间。历史保留在本机，不会同步到 V2EX。

## 预览图

### 主题工作台（紧凑表格 + 宽屏右侧摘要预览）
![主题工作台](assets/v3-topics-preview.png)

### 帖子详情页（Markdown 排版 + 终端内彩图解码）
![帖子详情页](assets/v3-detail.png)

### 评论区（阅读进度条 + 楼主徽标与 @提及高亮）
![评论区](assets/v3-comments.png)

### 单屏偏好设置（令牌验证 + 常用节点快选 + 内置代理）
![偏好设置](assets/v3-settings.png)



## 帮助
### 配置网络代理
* **方式一（推荐，应用内直接配置）**：启动 `go-v2ex` 后按 `,` 进入**偏好设置**，在 **网络代理** 一栏填入 `http://127.0.0.1:7890`（或 `socks5://127.0.0.1:1080`），按 `Ctrl+S` 保存即可立即生效；若希望忽略系统环境变量强制直连，可填入 `direct`。
* **方式二（终端环境变量）**：确认已开启代理软件后设置终端环境变量：
#### JetBrains
  * **设置** -> **工具** -> **终端** --> **项目设置:代环境变量**填入以下值
  * `http_proxy=http://127.0.0.1:7897;https_proxy=http://127.0.0.1:7897`
  * 随后打开一个新的终端窗口，开始享受~~~
#### vscode
* 打开设置, 搜索`terminal.integrated.env`
* 点击**在 settings.json 中编辑**, 增加以下配置
```json
{
  "terminal.integrated.env.linux": {
    "HTTP_PROXY": "http://127.0.0.1:7897",
    "HTTPS_PROXY": "http://127.0.0.1:7897"
  },
  "terminal.integrated.env.windows": {
    "HTTP_PROXY": "http://127.0.0.1:7897",
    "HTTPS_PROXY": "http://127.0.0.1:7897"
  }
}
```

## TODO 
- [x] 统一获取配置
- [x] 终端显示图片
- [x] 自动更新应用

## 感谢
* [Bubble Tea v2 (`charm.land/bubbletea/v2`)](https://github.com/charmbracelet/bubbletea)
* [Bubbles v2 (`charm.land/bubbles/v2`)](https://github.com/charmbracelet/bubbles)
* [Lip Gloss v2 (`charm.land/lipgloss/v2`)](https://github.com/charmbracelet/lipgloss)
* [Glamour v2 (`charm.land/glamour/v2`)](https://github.com/charmbracelet/glamour)
