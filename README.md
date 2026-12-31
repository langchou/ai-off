<h1 align="center">ai-off</h1>

<p align="center"><b>Every app switched AI on for you. This switches it off.</b></p>

<p align="center">Chrome, Edge, Firefox, Brave, Windows, VS Code and Zed. One command, and one to undo it.</p>

<p align="center"><img src="docs/demo.svg" width="760" alt="A terminal runs ai-off. It lists the AI features that are on in Chrome, Edge, Firefox and VS Code, asks once, and turns them all off."></p>

<p align="center">English · <a href="README.zh-CN.md">简体中文</a></p>

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/langchou/ai-off/main/install.sh | sh
```

Windows, in Terminal as Administrator:

```powershell
irm https://raw.githubusercontent.com/langchou/ai-off/main/install.ps1 | iex
```

With Go: `go install github.com/langchou/ai-off@latest`

## Use

```sh
ai-off                   # show what is on, then ask before turning it off
ai-off chrome edge       # only these apps
ai-off --except vscode   # keep AI in your editor
ai-off status            # look, change nothing
ai-off undo              # put everything back
```

On a Mac, browsers only accept these settings from a configuration profile, so macOS asks you to approve it once in System Settings.

## What it turns off

Each link goes to the vendor's own documentation of that switch.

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

Some apps have no switch that another program can set. For Word, Excel, PowerPoint, Outlook, Gmail and Apple Intelligence, `ai-off` tells you where to click.

## Why you can trust it

- **Official switches only.** It sets the policies and settings that Google, Microsoft, Mozilla, Brave and Zed document. It doesn't patch, delete or block anything.
- **It shows you first.** Nothing changes until you say yes.
- **Undo is exact.** It records what was there before and restores that. Your comments and formatting in `settings.json` survive. If you changed a setting yourself in the meantime, it leaves yours alone.
- **Tested on real browsers.** Every week, [CI](.github/workflows/ci.yml) turns the switches off on Windows, macOS and Linux, asks the real Chrome, Edge and Firefox what they see, undoes it, and asks again.
- **No network, no telemetry, no background process.** It is one small program that runs and exits.

## Questions

**Chrome now says "Managed by your organization".** That is how browsers label any policy, including one you set yourself. Nobody else has access. It goes away with `ai-off undo`.

**Will an update turn AI back on?** Policies stay in place when the app updates. New AI features may need a new switch, so run `ai-off` again after a big update.

**What about Recall?** `ai-off --recall` stops it. This is separate because Windows then deletes the snapshots you already have, and undo can't bring them back.

**Does Firefox still translate pages?** Yes. Translation runs on your own computer, so it stays available.

**Are you against AI?** No. I build tools for coding agents. I just want to choose where I use it.

## Add an app

Each app is one small file in [`apps/`](apps). If an app you use has a documented off switch, [add it](CONTRIBUTING.md). No Go needed.

## License

[MIT](LICENSE)
