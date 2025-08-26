# 🤖 Alice - Telegram Bot for DVACHE'S BAND

<div align="center">
  <img src="static/media/alice.jpg" alt="Alice Bot" width="200" height="200" style="border-radius: 50%;">
  
  [![Go](https://img.shields.io/badge/Go-1.23.5-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
  [![Telebot](https://img.shields.io/badge/Telebot-v4-blue?style=for-the-badge)](https://github.com/tucnak/telebot)
  [![MySQL](https://img.shields.io/badge/MySQL-Database-4479A1?style=for-the-badge&logo=mysql)](https://www.mysql.com/)
  [![OpenAI](https://img.shields.io/badge/OpenAI-GPT--4o--mini-412991?style=for-the-badge&logo=openai)](https://openai.com/)
</div>

## 📖 Description

**Alice** is a smart and interactive Telegram bot for the [DVACHE'S BAND](https://t.me/GRCMLBB) channel chat. The bot represents a 17-year-old rebel guitarist with character, who helps chat members have fun, play mini-games, and interact with each other.

### ✨ Features

- 🎮 **Gaming system** with internal currency (sugar and stolichnaya)
- 🤖 **AI integration** with GPT-4o-mini for natural communication
- 🛡️ **Moderation** with automatic spam and advertising removal
- 🏪 **Shop** with the ability to purchase stream activities
- 📊 **Rating system** and user profiles
- 💸 **Currency transfers** between users

## 🎯 Main Functions

### 👤 Profile and Settings
- `/account` - view profile with currency balance
- `/setname` - set personal nickname
- `/setemoji` - set personal emoji (costs 5000 sugar)

### 🎮 Mini-games
- `/basketball` - basketball betting game (x1.75 - x2 winnings)
- `/slots` - slot machine with various multipliers (up to x10)
- `/shake` - shake the sugar bowl every 4 hours (500-3000 sugar)

### 💰 Economic System
- `/pay` - transfer sugar to other users
- `/trade` - exchange stolichnaya for sugar (1:100)
- `/rating` - top 10 players by sugar amount
- `/shop` - shop with stream activities

### 📋 Information
- `/functions` - list of all available commands
- `/rules` - DVACHE'S BAND chat rules
- `/start` - welcome message (in DM)

## 🛠️ Technical Details

### Project Architecture
```
alica-telebot/
├── main.go                 # Entry point and command routing
├── config/                 # Configuration files
│   ├── config.go          # Main settings
│   ├── messages_config.go # Messages and texts
│   └── moderation.go      # Moderation settings
├── misc/
│   ├── functions/         # Helper functions
│   │   ├── aliase.go     # Command alias system
│   │   ├── db.go         # Database operations
│   │   └── gpt.go        # OpenAI integration
│   ├── handlers/          # Command handlers
│   │   ├── basic.go      # Basic commands
│   │   ├── profile.go    # User profile
│   │   ├── dice_games.go # Dice games
│   │   ├── shake.go      # Sugar bowl system
│   │   ├── shop.go       # Activity shop
│   │   ├── pay.go        # Currency transfers
│   │   └── ...
│   └── middlewares/       # Middleware handlers
│       └── advertising.go # Anti-spam system
└── static/
    └── media/
        └── alice.jpg      # Bot avatar
```

### Used Technologies
- **Language**: Go 1.23.5
- **Telegram API**: gopkg.in/telebot.v4
- **Database**: MySQL with github.com/go-sql-driver/mysql driver
- **AI**: OpenAI GPT-4o-mini API
- **Cryptography**: filippo.io/edwards25519

## 🚀 Installation and Setup

### Prerequisites
- Go 1.23+ 
- MySQL server
- Telegram Bot Token (get from [@BotFather](https://t.me/BotFather))
- OpenAI API key

### Installation Steps

1. **Clone the repository**
   ```bash
   git clone https://github.com/levitskyyy/alice-telebot.git
   cd alice-telebot
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure settings**
   
   Edit the `config/config.go` file:
   ```go
   var BotToken string = "YOUR_BOT_TOKEN"
   var OpenAIKey string = "YOUR_OPENAI_API_KEY"
   var GroupID int64 = -1001234567890  // Your chat ID
   var SupportID int64 = -1001234567890 // Support chat ID
   ```

4. **Configure database**
   
   Update DSN in `misc/functions/db.go`:
   ```go
   DSN := fmt.Sprintf("username:password@tcp(localhost:3306)/database_name")
   ```

5. **Create users table in MySQL**
   ```sql
   CREATE TABLE users (
       id BIGINT PRIMARY KEY,
       name VARCHAR(255),
       emoji VARCHAR(10),
       sugar BIGINT DEFAULT 0,
       stolichnaya BIGINT DEFAULT 0,
       stime TIMESTAMP DEFAULT CURRENT_TIMESTAMP
   );
   ```

6. **Run the bot**
   ```bash
   go run main.go
   ```

## 🎮 Game Mechanics

### 💰 Currencies
- **🍬 Sugar** - main currency, earned through chat activity and games
- **🍾 Stolichnaya** - premium currency, earned through donations

### 🎯 Ways to Earn
- **Chat activity**: 10% chance to get 1-50 sugar per message
- **Sugar bowl**: shaking every 4 hours (500-3000 sugar)
- **Games**: basketball and slots with various coefficients
- **Donations**: stolichnaya for supporting the channel

## 🤖 AI Capabilities

Alice uses GPT-4o-mini for:
- Natural communication with users
- Responding to name mentions ("alice", "bot", "aliska")
- Maintaining conversation context
- Emulating the character of a 17-year-old rebel guitarist

## 🛡️ Moderation System

- Automatic removal of advertising links
- Exceptions for allowed domains
- Protection from channel spam
- Administrator notifications about violations

## 🏪 Activity Shop

Users can purchase various stream activities:
- 🎮 Hero order (30,000-100,000 sugar)
- 🎵 Track order (40,000 sugar)
- 💃 Twerk (300,000 sugar)
- 👗 Cosplay (4,000 stolichnaya)
- And much more...

## 📝 Alias System

Each command supports multiple aliases:
- `/account` = `/аккаунт` = `/акк` = `/а` = `!a` = `.a`
- `/basketball` = `/баскетбол` = `/basket` = `!b` = `.bk`
- Prefixes: `/`, `!`, `.`

## 🔗 Useful Links

- 📺 [DVACHE YouTube Channel](https://youtube.com/@dvachez)
- 🎮 [Twitch Channel](https://twitch.tv/dvachez)
- 📢 [Telegram Channel](https://t.me/DVACHESLA)
- 💬 [Telegram Chat](https://t.me/GRCMLBB)

## 👥 Authors

- **DVACHE** - idea and concept
- **Levitsky (Levak)** - development and programming
- **Rahma** - project sponsor

## 📄 License

This project is private and intended for use in the DVACHE'S BAND community.

---

<div align="center">
  <strong>Made with ❤️ for the DVACHE'S BAND community</strong>
</div>
