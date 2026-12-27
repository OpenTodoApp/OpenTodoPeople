---
name: after
description: Write down a meeting, a call or a message with someone in OpenTodo People, with what to remember and what was promised. Use when the user tells how it went with someone, or runs /opentodo-people:after.
---

# After you saw someone

Follow the `opentodo-people-mcp` skill's rules throughout.

1. Take what the user said as it is. If they said nothing yet, ask one question: "How was it?"
2. Call `read_sentence` with their words. Show what was understood as a short list: the moment, what to remember, promises and their days, and anyone new.
3. Ask about anything unsure, then `save_items`.
4. Say in one line what was written, and that `undo` takes it back.
