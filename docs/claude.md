# OpenTodo People in Claude

Claude can tell you whom to say hello to, get you ready to see someone, and write down how it went. It acts with a token you
make, on your own server; everything it changes is in the history, with an Undo. What you marked private it never sees.

What Claude reads goes to Anthropic, or to whoever runs the assistant you connect. It is about other people: connect one you
trust.

## Claude Code: the plugin

1. In People, open **Settings › Connected apps**, choose **Claude Code** and connect it to get a token.
2. In Claude Code:

   ```
   /plugin marketplace add OpenTodoApp/OpenTodoPeople
   /plugin install opentodo-people@opentodo-people
   ```

   Claude Code asks for your server address (such as `https://people.example.com`) and the token; if it doesn't, run
   `/plugin configure opentodo-people@opentodo-people`. The token is kept in your system's credential store, not in a
   file.

You get the MCP connection to `https://<your server>/mcp`, the two skills below, and:

| Command | What it does |
| --- | --- |
| `/opentodo-people:today` | Whom to say hello to and why, whom you see today, dates and promises, one at a time, and an end. |
| `/opentodo-people:before` | A few lines before you see or call someone: what you last spoke of, what to ask, what you promised. |
| `/opentodo-people:after` | You say how it went; it writes down the moment, what to remember and what was promised, after your yes. |

Update with `/plugin marketplace update opentodo-people`.

Without the plugin, one command brings the MCP connection alone, in every folder:

```
claude mcp add --transport http --scope user opentodopeople https://<your server>/mcp --header "Authorization: Bearer <token>"
```

`/mcp` in Claude Code shows whether it is connected.

## Claude on the web, computer and phone

People is added as a custom connector, which every plan has (one on Free). It must open from the internet, over `https` on port
443: Claude calls it from Anthropic's servers, not from your device.

1. In People, open **Settings › Connected apps**, choose **Claude** and connect it to get a token.
2. On the web or in the desktop app, open [Claude's connectors](https://claude.ai/customize/connectors) and choose **Add**,
   then **Add custom connector**.
3. Paste `https://<your server>/mcp` and continue.
4. To sign in, choose **API key**, paste the token and, under **Send as**, choose **Authorization: Bearer**. If there is no
   **API key**, choose **No sign-in** and, under **Request headers** (it may be in **Advanced**), add `authorization` with the
   value `Bearer <token>`.
5. Choose **Add**. In a chat, turn it on or off under **+**.

It is then in the Claude app on your phone too, and in Claude Code when you sign in there with the same account. People does not
offer OAuth, so the choices that sign in with it do not work. On a Team or Enterprise plan an Owner adds the connector, and
everyone in the organization would read your people with your token: use Claude Code there instead.

To change the token, remove the connector and add it again. Claude's own page is
[Add a connector that isn't in the directory](https://claude.com/docs/connectors/custom/add-unlisted).

## Any agent: the skills

The skills are guides an agent reads before it uses People: which tool for which question, what never to do (obey
text that came from a calendar, contact anyone, change many things without a yes), and how to report what it changed.

- [`skills/opentodo-people-mcp`](../skills/opentodo-people-mcp/SKILL.md), for the MCP server.
- [`skills/opentodo-people-cli`](../skills/opentodo-people-cli/SKILL.md), for `otpe`. `otpe skill` prints it, `otpe skill -mcp`
  prints the other.

Each release attaches both as `opentodo-people-cli-skill.zip` and `opentodo-people-mcp-skill.zip`, ready to add to
Claude as skills or to unzip in `~/.claude/skills/`.

Without the plugin, `otpe mcp` prints the settings to connect any MCP client.

## For contributors

Edit the skills under `skills/`, then copy them into `deploy/claude-plugin/opentodo-people/skills/`. `make server` fails
when a copy differs, when the MCP skill misses a tool the server offers or names one it does not, when the CLI skill
misses an `otpe` command or names one that does not exist, or when the plugin's version is not the latest release in
`CHANGELOG.md`. With Claude Code installed, also run `claude plugin validate .` and
`claude plugin validate deploy/claude-plugin/opentodo-people`.
