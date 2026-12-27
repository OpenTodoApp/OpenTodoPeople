# OpenTodo People

1. Install the add-on, write a **Setup code** of 12 characters or more in **Configuration**, and start it. The first
   install takes a minute: Home Assistant builds it on your machine.
2. **Open Web UI** opens People on port 8082 of your Home Assistant machine. Make your account with the code. A server is
   for one person.

Behind a reverse proxy, set **Address** to the https address people open. People opens in its own tab, not in Home
Assistant's sidebar, because it needs an address of its own.

Everything People stores is in the add-on's folder, which Home Assistant's backups include; the add-on stops while it is
copied. Uninstalling deletes it.

Guide: https://github.com/OpenTodoApp/OpenTodoPeople/blob/main/docs/install.md. Problems:
https://github.com/OpenTodoApp/OpenTodoPeople/issues
