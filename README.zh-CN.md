<h1 align="center">ai-off</h1>

<p align="center"><b>每个软件都替你打开了 AI。这个工具把它们关掉。</b></p>

<p align="center">支持 Chrome、Edge、Firefox、Brave、Windows、VS Code 和 Zed。一条命令关闭，一条命令还原。</p>

<p align="center"><img src="docs/demo.svg" width="760" alt="在终端运行 ai-off：列出 Chrome、Edge、Firefox 和 VS Code 里开着的 AI 功能，确认一次后全部关闭。"></p>

<p align="center"><a href="README.md">English</a> · 简体中文</p>

## 安装

macOS 和 Linux：

```sh
curl -fsSL https://raw.githubusercontent.com/langchou/ai-off/main/install.sh | sh
```

Windows，用管理员身份打开终端：

```powershell
irm https://raw.githubusercontent.com/langchou/ai-off/main/install.ps1 | iex
```

用 Go 安装：`go install github.com/langchou/ai-off@latest`

## 使用

```sh
ai-off                   # 列出开着的 AI 功能，确认后再关
ai-off chrome edge       # 只处理这几个软件
ai-off --except vscode   # 保留编辑器里的 AI
ai-off status            # 只看，不改
ai-off undo              # 全部还原
```

在 Mac 上，浏览器只接受来自描述文件的设置，所以 macOS 会让你在“系统设置”里批准一次。

## 会关掉什么

每个链接都指向厂商自己的文档。

<!-- table: go run ./tools/readme -->
| App | Turned off | macOS | Windows | Linux |
|---|---|:-:|:-:|:-:|
| **Windows**<br>`windows` | [Click to Do](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disableclicktodo) · [Recall snapshots](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disableaidataanalysis) (with `--recall`) · [AI agent in Settings (Enterprise and Education only)](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disablesettingsagent) · [Paint: Cocreator](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disablecocreator) · [Paint: generative fill](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disablegenerativefill) · [Paint: Image Creator](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-windowsai#disableimagecreator) · [Notepad: AI writing](https://learn.microsoft.com/en-us/windows/client-management/manage-notepad) |  | ✓ |  |
| **Google Chrome**<br>`chrome` | [Gemini in Chrome](https://chromeenterprise.google/policies/#GeminiSettings) · [AI Mode in the address bar and new tab page](https://chromeenterprise.google/policies/#AIModeSettings) · [On-device AI model (download and storage)](https://chromeenterprise.google/policies/#GenAILocalFoundationalModelSettings) · [Default for every other generative AI feature](https://chromeenterprise.google/policies/#GenAiDefaultSettings) · [Help me write](https://chromeenterprise.google/policies/#HelpMeWriteSettings) · [Sharing page content with AI Mode and Lens](https://chromeenterprise.google/policies/#SearchContentSharingSettings) · [Sharing open tabs with AI Mode](https://chromeenterprise.google/policies/#SmartTabSharingSettings) · [Gemini acting on web pages](https://chromeenterprise.google/policies/#GeminiActOnWebSettings) · [Gemini Spark connecting to Chrome](https://chromeenterprise.google/policies/#GeminiSparkSettings) · [Third-party AI chat in the address bar](https://chromeenterprise.google/policies/#ThirdPartyAiChatSettings) · [AI in autofill](https://chromeenterprise.google/policies/#AutofillGenAiSettings) · [Talk to type](https://chromeenterprise.google/policies/#VoiceTypingSettings) · [Try on you (shopping)](https://chromeenterprise.google/policies/#TryOnYouSettings) · [AI themes](https://chromeenterprise.google/policies/#CreateThemesSettings) · [AI in DevTools](https://chromeenterprise.google/policies/#DevToolsGenAiSettings) | ✓ | ✓ | ✓ |
| **Microsoft Edge**<br>`edge` | [Sidebar, where Copilot lives](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/hubssidebarenabled) · [Copilot button in the toolbar (work accounts)](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/microsoft365copilotchaticonenabled) · [Copilot on the new tab page](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/newtabpagebingchatenabled) · [Copilot new tab page (work accounts)](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/copilotnewtabpageenabled) · [Copilot suggestions in the address bar](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/copilotaddressbarsuggestionsenabled) · [Copilot reading your pages](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/copilotpagecontext) · [Copilot reading your pages and history (work accounts)](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/edgeentracopilotpagecontext) · [Sharing history with Copilot Search (work accounts)](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/sharebrowsinghistorywithcopilotsearchallowed) · [AI writing in text fields](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/composeinlineenabled) · [On-device AI model (download and storage)](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/genailocalfoundationalmodelsettings) · [Websites using the built-in AI model](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/builtinaiapisenabled) · [AI history search](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/edgehistoryaisearchenabled) · [AI themes](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies/aigenthemesenabled) | ✓ | ✓ | ✓ |
| **Firefox**<br>`firefox` | [Every AI feature: chatbot sidebar, link summaries, tab groups and more](https://firefox-admin-docs.mozilla.org/reference/policies/aicontrols/) | ✓ | ✓ | ✓ |
| **Brave**<br>`brave` | [Leo, the AI assistant](https://github.com/brave/brave-core/blob/master/components/policy/resources/templates/policy_definitions/BraveSoftware/BraveAIChatEnabled.yaml) · [On-device AI](https://github.com/brave/brave-core/blob/master/components/policy/resources/templates/policy_definitions/BraveSoftware/BraveLocalAIEnabled.yaml) | ✓ | ✓ | ✓ |
| **VS Code**<br>`vscode` | [Chat, inline suggestions and Copilot](https://code.visualstudio.com/docs/agents/reference/ai-settings) | ✓ | ✓ | ✓ |
| **Zed**<br>`zed` | [Agent panel, edit predictions and every other AI feature](https://zed.dev/docs/reference/all-settings) | ✓ | ✓ | ✓ |
<!-- /table -->

有些软件的开关只能在软件里改。Word、Excel、PowerPoint、Outlook、Gmail 和 Apple 智能，`ai-off` 会告诉你去哪里点。

## 为什么可以放心用

- **只用官方开关。** 只设置 Google、微软、Mozilla、Brave 和 Zed 写在文档里的策略和选项，不打补丁，不删文件，不拦截网络。
- **先给你看。** 你确认之前什么都不改。
- **还原是精确的。** 它会记下原来的值再改回去，`settings.json` 里的注释和格式都不变。如果你后来自己改过某一项，它不会动你的。
- **用真浏览器测试。** [CI](.github/workflows/ci.yml) 每周在 Windows、macOS 和 Linux 上关一遍，让真实的 Chrome、Edge 和 Firefox 报告看到的设置，然后还原，再问一遍。
- **不联网，不收集数据，不常驻后台。** 就是一个小程序，运行完就退出。

## 常见问题

**Chrome 显示“由贵单位管理”？** 浏览器对所有策略都这样显示，包括你自己设的，并没有别人能管理你的浏览器。运行 `ai-off undo` 后就会消失。

**软件更新后 AI 会不会又打开？** 策略在更新后仍然有效。但新出的 AI 功能可能有新的开关，大版本更新后再运行一次 `ai-off` 就好。

**Recall 呢？** 用 `ai-off --recall` 关闭。它单独列出来，是因为 Windows 会同时删掉已有的快照，还原也找不回来。

**Firefox 还能翻译网页吗？** 能。翻译在你自己的电脑上运行，所以保留。

**你反对 AI 吗？** 不反对，我自己就在做编程智能体的工具。我只是想自己决定在哪里用它。

## 添加软件

每个软件对应 [`apps/`](apps) 里的一个小文件。如果你用的软件有写进文档的 AI 开关，欢迎[加进来](CONTRIBUTING.md)，不需要会 Go。

## 许可证

[MIT](LICENSE)
