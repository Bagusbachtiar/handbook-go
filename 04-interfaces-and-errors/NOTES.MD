interfaces and errors

an interface (type Notifier interface) defines a rulebook of required methods (Send(message string) error) so your main function (NotifyUser) can run any tool that follows that rule without caring which specific tool it is

Interface (Notifier): Defines the rule/behavior ("must be able to Send(message string) error").

Structs (WhatsApp, Email): Provide the actual implementation (how to send via phone vs. email).


• Why It Matters in Real Jobs: Later, when you write unit tests, you can create a FakeNotifier struct with Send(message string) error and plug it into NotifyUser without sending real WhatsApp messages or emails.


Why Defining the Rulebook First Is So Powerful

• Zero if/else spaghetti: Without an interface, NotifyUser would need if channel == "whatsapp" { ... } else if channel == "email" { ... }.
• Plug-and-Play Expansion: With Notifier defined first, NotifyUser stays 10 lines forever—even if your company adds SMS, Slack, and Push Notifications next year!