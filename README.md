<p align="center">
  <img src="docs/learnuggget-banner.png" alt="learNuggget – your knowledge, card by card." width="100%">
</p>

# learNuggget

**learNuggget** is a flashcard web app. Create your own collections, sort them into groups, fill them with cards (math formulas with LaTeX work too) and practice them in three game modes. Every user has their own account and only sees their own groups, collections and cards.

> **Status: Preview.** There is no official production release yet. A preview version is available on the [`test-prod`](https://github.com/MartinNagypal/learNuggget/tree/test-prod) branch. Anyone can use it, and it will keep getting updates. The [Quick start](#quick-start-with-docker) below uses this branch.

<p align="center">
  <img src="docs/learnuggget-home.png" alt="The learNuggget home page with groups and collections" width="100%">
</p>

## Contents

- [Features](#features)
- [Quick start with Docker](#quick-start-with-docker)
- [Environment variables](#environment-variables)
- [User guide](#user-guide)
- [AI prompt for bulk import](#ai-prompt-for-bulk-import)
- [Local development](#local-development)
- [Tech stack](#tech-stack)
- [Roadmap](#roadmap)
- [License](#license)

## Features

**Accounts**
- Register and log in with username and password
- Secure passwords (bcrypt), session cookie (`HttpOnly`), sessions last 12 hours
- Login is locked for 5 minutes after 5 wrong passwords
- Log out, log out from all devices, delete your account

**Organizing**
- Sort collections into **groups** (for example one group per subject)
- A **Default** group for everything else
- Every collection shows its number of cards, marked cards, average score and last score

**Cards**
- Add cards **one by one** or **many at once** (bulk import)
- **LaTeX** math formulas (rendered with [KaTeX](https://katex.org/))
- **Line breaks** inside questions and answers with `\n`
- **Mark** cards with a star and practice only the marked ones
- Delete cards while learning

**Learning**
- Three game modes: **Infinity**, **One-try** and **Practice**
- Play cards in order or **shuffled**
- Keyboard and swipe controls
- Scores are saved per collection, so you can see if you got better

**Social**
- Your personal **profile score**
- **Global Top 5** ranking of all users

**Admin**
- The first registered user becomes the **admin (root)**
- Admin panel with statistics (users, groups, collections, cards) and a user list
- The admin can log out or delete other users

**Other**
- Installable as an app on phone and desktop (PWA)
- Ready for production with Docker, automatic HTTPS (Caddy) and nightly database backups

## Quick start with Docker

You only need [Docker](https://docs.docker.com/get-docker/) with Docker Compose.

**1. Get the code**

```bash
git clone -b test-prod https://github.com/MartinNagypal/learNuggget.git
```

```bash
cd learNuggget
```

**2. Create your settings file**

```bash
cp .env.example .env
```

Open `.env` in any text editor and change the values if you want (see [Environment variables](#environment-variables)). For a first test on your own computer you can keep everything as it is.

**3. Create the data folder** (Linux servers only)

The database is stored in the `data` folder. The app runs as user `10001` inside the container, so this user must own the folder:

```bash
mkdir -p data && sudo chown -R 10001:10001 data
```

**4. Start**

```bash
docker compose up -d --build
```

Now open **https://localhost** in your browser. Because it is a local certificate, your browser may show a warning the first time. That is normal for `localhost`; you can continue.

**Useful commands**

| What | Command |
| --- | --- |
| Stop the app | `docker compose down` |
| Show the logs | `docker compose logs -f app` |
| Update after `git pull` | `docker compose up -d --build` |

Your data stays in the `data` folder, also when you stop or rebuild the app.

## Environment variables

You change these in the `.env` file. After a change, run `docker compose up -d` again.

| Variable | What it does | Default |
| --- | --- | --- |
| `DOMAIN` | The address of your app, for example `cards.example.com`. Caddy gets an HTTPS certificate for it automatically. Your domain must point to your server. Use `localhost` to test on your own computer. | `localhost` |
| `DATA_DIR` | Folder on your computer where the database and the backups are stored. | `./data` |
| `BACKUP_RETENTION_DAYS` | How many days the nightly backups are kept. | `7` |
| `TZ` | Time zone, used for the backup time. | `Europe/Berlin` |

Example `.env` for a real server:

```env
DOMAIN=cards.example.com
DATA_DIR=./data
BACKUP_RETENTION_DAYS=14
TZ=Europe/Berlin
```

<details>
<summary>Advanced: all backend variables (for running without Docker)</summary>

Docker Compose already sets these for you. You only need them if you run the backend yourself.

| Variable | What it does |
| --- | --- |
| `APP_ENV` | `production` turns on the secure cookie and turns off request logs |
| `LISTEN_ADDR` | Address the backend listens on (default `:3000`, in production `127.0.0.1:3000`) |
| `ALLOWED_ORIGINS` | Allowed web addresses (CORS), comma separated |
| `TRUSTED_PROXIES` | IPs of your reverse proxy, comma separated (default `127.0.0.1,::1`) |
| `DB_PATH` | Path of the SQLite database file (default `learNuggget.db`) |
| `BACKUP_DIR` | Folder for nightly backups (empty = no backups) |
| `BACKUP_RETENTION_DAYS` | Days to keep backups (default `7`) |
| `STATIC_DIR` | Folder with the built frontend; if set, the backend serves it and the API under `/api` |

A setup without Docker (Caddy + systemd) is described in [`deploy/README.md`](deploy/README.md).

</details>

## User guide

### 1. Create an account

Open the app and click **Register**.

- Username: 5 to 32 characters (letters, numbers, `_`, `.`, `-`)
- Password: 8 to 32 characters, with at least one uppercase letter, one lowercase letter and one number

> The **first** account on a new installation becomes the admin. You find the **Admin Panel** under **Social → Settings**.

### 2. Groups and collections

A **collection** is a deck of cards. A **group** is a folder for collections.

- **New group:** open **New Group** at the bottom of the home page, type a name, click **Add**.
- **New collection:** open a group (click its name) and click **New Collection**. Collections without a group go into **Default**.

### 3. Add cards

Click the **arrow button** (<kbd>⌄</kbd>) on a collection. Two boxes open:

**Single card:** type the question and the answer, then click **Add**.

**Bulk add:** paste many cards at once and click **Add**. The format is:

```text
Question@@Answer;;
```

- `@@` separates the question from the answer
- `;;` ends a card
- You can put each card on its own line, that makes it easier to read

Example:

```text
Capital of France?@@Paris;;
What is 2 + 2?@@4;;
Solve for x: $$2x = 6$$@@$$x = 3$$;;
Name the three primary colors@@Red\nYellow\nBlue;;
```

Limits: up to 500 cards per import, 2000 cards per collection and 5000 characters per question or answer.

### 4. Formatting: LaTeX and line breaks

These rules work the same in single cards and in bulk add.

| What you want | What you type | Example |
| --- | --- | --- |
| Math formula | Put it between `$$` and `$$` | `$$\frac{a}{b}$$` |
| New line | Type `\n` (backslash + n) | `First line\nSecond line` |
| `@@` or `;;` as normal text (bulk add only) | Put a backslash in front | `\@@` and `\;;` |

Good to know:

- Text and formulas can be mixed: `The area is $$A = \pi r^2$$ for a circle`.
- `\n` **inside** `$$ … $$` is **not** a line break, so LaTeX commands like `\neq` or `\nu` still work.
- Pressing <kbd>Enter</kbd> in the bulk box does **not** create a line break on the card. Use `\n`.

More examples:

```text
Quadratic formula?@@$$x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}$$;;
Is $$1 \neq 2$$?@@Yes;;
Steps of the scientific method?@@1. Question\n2. Hypothesis\n3. Experiment\n4. Conclusion;;
```

### 5. Game modes

<p align="center">
  <img src="docs/learnuggget-modes.png" alt="The three game modes Infinity, Practice and One-try" width="100%">
</p>

Every collection has three buttons to start learning:

| Button | Mode | How it works | Score |
| --- | --- | --- | --- |
| ∞ | **Infinity** | Browse the cards as long as you want. No right or wrong, no end. | none |
| 🎯 | **One-try** | Every card is asked once. Click **Right** or **Wrong**. Done when all cards are answered. | % of right answers |
| 🏋️ | **Practice** | Click **Right** or **Wrong**. Right cards leave the round, wrong cards come back. Done when you know all cards. | Lower with every wrong answer |

**Controls**

- Click or tap a card to flip it.
- **Infinity:** <kbd>Space</kbd> flips the card, <kbd>←</kbd> <kbd>→</kbd> go back and forward. On phones, swipe left or right.
- The **shuffle button** switches between the original order and a random order.
- The **star button** ⭐ marks a card.

After a round you see your score and whether it went up or down compared to last time. Then you can **Learn Again**, **Learn Marked Cards** or go **Home**.

### 6. Marked cards

Mark difficult cards with the ⭐ while learning. Then open the **Learn** tab: there you can practice all marked cards from all collections together, or only the marked cards of one collection.

### 7. Delete things

All deletions ask for a second click, so you don't delete something by accident.

| What | How |
| --- | --- |
| **A card** | Start the collection in **Infinity** mode, go to the card and click the 🗑️ button **twice**. (In the other modes the button is disabled.) |
| **A collection** (with all its cards) | Click the 🗑️ button on the collection **twice** within 3 seconds. |
| **A group** | Click the 🗑️ icon next to the group name **twice** within 3 seconds. The **Default** group can't be deleted. |
| **Your account** | **Social → Settings → Delete Account** |

### 8. Scores and ranking

- Each collection remembers your **last** and **average** score.
- Your **profile score** (in the **Social** tab) is the average of your collections. Only collections with at least 5 cards count.
- The **Global Top 5** shows the users with the highest profile score.

## AI prompt for bulk import

Want an AI (ChatGPT, Claude, …) to create cards for you? Copy this prompt, replace the last line with your topic, and paste the answer into **Bulk add**.

```text
Create flashcards for my flashcard app. Follow these rules exactly:

FORMAT
- Every card is: Question@@Answer;;
- "@@" separates question and answer. ";;" ends the card.
- Put every card on its own line.
- Do not use numbering, bullet points, headings or Markdown.
- Output ONLY the cards inside one code block, nothing else.

MATH (LaTeX)
- Write every formula between $$ and $$, for example: $$\frac{a}{b}$$
- Never use a single $ or \( \) or \[ \].
- Text and formulas can be mixed: The area is $$A = \pi r^2$$

LINE BREAKS
- A real line break (Enter) inside a card is NOT allowed.
- For a new line inside a question or answer, write \n
- Do not use \n inside $$ ... $$.

SPECIAL CHARACTERS
- If "@@" or ";;" must appear as normal text, write \@@ or \;;

EXAMPLE
Capital of France?@@Paris;;
Solve for x: $$2x = 6$$@@$$x = 3$$;;
Three primary colors?@@Red\nYellow\nBlue;;

Keep questions short and clear. Answers should be short, but correct and complete.

TOPIC: [write your topic here, for example "20 cards about the French Revolution"]
```

## Local development

For working on the code without Docker you need [Node.js](https://nodejs.org/) and [Go](https://go.dev/) (version in `backend/go.mod`).

**Backend** (runs on `http://localhost:3000`, creates `learNuggget.db` on first start):

```bash
cd backend && go run .
```

**Frontend** (in a second terminal, in the project folder):

```bash
npm install && npm run dev
```

Open the address Vite shows (usually `http://localhost:5173`). Vite forwards everything under `/api` to the backend.

## Tech stack

| Part | Technology |
| --- | --- |
| Frontend | [Svelte 5](https://svelte.dev/), [Vite](https://vite.dev/) |
| Formulas | [KaTeX](https://katex.org/) |
| Backend | [Go](https://go.dev/) with [Gin](https://gin-gonic.com/) |
| Database | SQLite ([`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), no CGO) |
| Deployment | Docker, Docker Compose, [Caddy](https://caddyserver.com/) (HTTPS) |

## Roadmap

- [ ] Add friends and compare scores
- [ ] Global collections everyone can see
- [ ] Practice random cards from all collections
- [ ] Dark mode
- [ ] Level system
- [ ] Render code and circuit symbols (besides LaTeX)

## License

This project is licensed under the MIT License, see [LICENSE](LICENSE).

---

<p align="center">
  Martin Nagypal · by <b>ChickenNuggget</b>
</p>
