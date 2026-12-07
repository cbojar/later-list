# later-list

The later list is a telegram bot designed to hold and share a list of links for later. Links can be added via a telegram
chat, or via the HTTP API (on port 61922). The list of links can also be retrieved via both methods as well.

## NO SECURITY

This application has no security whatsoever. Anyone can access and see everything from anyone else who can reach the
service over HTTP.

## How to use

Set up a bot account on telegram. Once set up, set the environment variable TELEGRAM_BOT_KEY with the telegram bot key
given. If using Docker, this can be set as an environment variable on the container. Start the service. Start a chat
with the bot by sending `/start`. This will initialize a list for your user. Nothing can be added for a user via the
HTTP API unless the user has started in the app. Once running, links can be shared either as a message containing only
the link URL in telegram, or via the HTTP API.

## The ephemerality of things: "All we are is dust in the wind, dude."

All data in the app is stored in memory, and disappears when the app is stopped or restarted. Eventually, persistence
might be added, but for now, it isn't there. so beware. All the links are sent to the telegram chat, so they can be
viewed there later, assuming the messages aren't deleted. You have to `/start` again every time the server restarts.
