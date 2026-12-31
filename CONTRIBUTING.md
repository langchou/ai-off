# Add an app

You need two things: a switch that turns an AI feature off, and a page where the vendor documents it. ai-off doesn't use hidden flags or patches, because those break without notice.

1. Copy the closest file in [`apps/`](apps) and change it.

   | Field | Meaning |
   |---|---|
   | `installed` | Paths per system. The app counts as installed if one of them exists. |
   | `store` | Where the app reads its settings on each system. |
   | `switches` | The key, the value that means off, a short name, and the link to the documentation. |

   The kinds of `store`:

   | `type` | For |
   |---|---|
   | `settings` | A JSON file with comments, like the editors use |
   | `json` | A policy file on Linux |
   | `registry` | Windows |
   | `profile` | A policy on macOS |

2. If a switch deletes something that undo can't bring back, give it a `warning` and make it opt-in with `optin`.
3. Run `go test ./...` and `go run ./tools/readme`.
4. Try `ai-off <app>` and `ai-off undo <app>` on your own computer, and say in the pull request which system and app version you used.

For an app that has no such switch, add the steps to [`apps/manual.json`](apps/manual.json), with a link to the vendor's help page.
