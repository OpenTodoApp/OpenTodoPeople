---
name: today
description: Show whom the user may want to get in touch with today in OpenTodo People, the dates coming up and their open promises. Use when the user asks whom to call or write to, or runs /opentodo-people:today.
---

# Today's people

Follow the `opentodo-people-mcp` skill's rules throughout.

1. Call `get_today`. In a few warm, short lines say: today's appointments with people they know, birthdays and dates coming up, promises due, and the hellos, each with when they were last in touch and what to pick up from.
2. Offer to help with one: `get_person` and a short draft in the user's own tone. They send it.
3. When they say they did it ("I called Tom, he's fine"), use `read_sentence`, show how it was read, and `save_items`.
4. If someone is not for today, `not_now` with the days they say. Never insist.
5. When there is nothing, say so and stop. Do not go looking for more.
