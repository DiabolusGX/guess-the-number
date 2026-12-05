# Privacy Policy

**Last updated:** December 5, 2026

This policy explains what data the **Guess The Number** Discord bot ("the bot", "we") stores, why, how long we keep it, and how you can get it deleted. The bot is open source, so you can check everything described here in this repository.

## Summary

- We store **game data only**: the numbers you guess, the games you win, and the points you earn.
- We use this data to run games, show post-game statistics and power server leaderboards. Nothing else.
- We **do not** store your email address, username, display name, avatar, IP address, or any other personal information.
- We **do not** sell, rent or share your data, use it for advertising or tracking, or use it to train AI or machine learning models.
- You can ask us to **delete your data** at any time through our [support server](https://discord.gg/8kdx63YsDf). We complete requests within 30 days.

## What we store

### About players

| Data | Why |
|------|-----|
| Your Discord user ID (a numeric ID, e.g. `123456789012345678`) | To link guesses, wins and points to the right player |
| The numbers you guess, when you guessed them, and how close each guess was | To show post-game stats such as most-guessed numbers, top guessers and closest guesses |
| Your total wins and points in each server | To power `/leaderboard` and `/user info` |

Your username and avatar are **not** stored. When the bot shows your name on a leaderboard or stats page, it gets it from Discord at that moment.

### About servers

| Data | Why |
|------|-----|
| Server, channel and message IDs | To know where a game is running and to link to game messages |
| Game details (answer, number range, points, winner, start and end time) | To run the game and show its stats |
| Server settings chosen by admins (bot manager role, winner/required/lock roles, log channel, custom win message, auto-restart and hint options) | To apply the server's configuration |

When the bot is added to or removed from a server, it posts a short notice in a private channel on our own Discord server with the server's name, ID, owner ID and member count. This helps us understand the bot's reach and spot abuse. It is not stored in our database.

## How we use message content

The bot uses Discord's Message Content access only to read messages in channels where a game is running, so it can tell whether a message is a guess. Only the guessed number is kept. All other message content is ignored and never stored or logged.

## What we don't store

- Email addresses, phone numbers or any login information
- Usernames, display names, nicknames or avatars
- Message content other than the guessed numbers
- IP addresses, location or device information
- Anything from your Discord profile, your other servers or your friends list

## How long we keep it

- **Live game data** is held in a short-term cache while a game runs and is cleared automatically within 24 hours.
- **Server settings** are deleted automatically when the bot is removed from the server.
- **Game history, guesses, wins and points** are kept so leaderboards and stats keep working, until you or a server admin ask us to delete them.
- **Error reports** are kept by our error-tracking service for a limited time (90 days or less) and then deleted automatically.

## How we protect it

Data is stored in a private database that is not reachable from the internet. Only the bot and its maintainer can access it. Bot credentials and database passwords are kept secret and never published in this repository.

## Third parties

- **Discord**: the bot runs on Discord, and your use of Discord is covered by [Discord's Privacy Policy](https://discord.com/privacy).
- **Error monitoring**: when something breaks, error reports are sent to [Sentry](https://sentry.io/privacy/) so we can fix it. These reports can contain technical details such as server, channel or user IDs. They do not contain personal information or message content.

We do not share data with anyone else, unless the law requires us to.

## Your rights and data deletion

You can ask us to:

- **Delete** your data: your guesses, wins and points, in one server or in all servers.
- **Get a copy** of the data we hold about you.
- **Correct** data you believe is wrong.

### How to request deletion

1. Join our [support server](https://discord.gg/8kdx63YsDf).
2. Open a support request and say you want your data deleted.
3. Tell us your Discord user ID, and which server(s) it applies to, or "all servers".
4. We confirm it is your account by talking to you from that same account, then delete the data and let you know when it is done.

We complete deletion and copy requests **within 30 days**. Once deleted, your points and wins are gone from leaderboards and cannot be restored.

### For server admins

- Removing the bot from your server deletes its settings for that server automatically.
- To also delete the server's game history, guesses and leaderboard, ask in the [support server](https://discord.gg/8kdx63YsDf) from the server owner's account, or from an account with the Manage Server permission. We complete these requests within 30 days too.

## Children

The bot is meant only for people allowed to use Discord under [Discord's Terms of Service](https://discord.com/terms), which means at least 13 years old, or older where local law requires it. We do not knowingly collect personal information from anyone. If you believe a child's data is stored, contact us and we will delete it.

## Changes

If this policy changes, we will update this file and the "Last updated" date. For important changes, we will also announce them in our [support server](https://discord.gg/8kdx63YsDf). The full history of changes is visible in this repository's commit history.

## Contact

Questions or requests: join our [support server](https://discord.gg/8kdx63YsDf) or [open an issue on GitHub](https://github.com/DiabolusGX/guess-the-number/issues). Please don't post personal details in public GitHub issues.
