# SAT Vocabulary Practice App

An interactive web application to practice SAT vocabulary words with AI-generated multiple choice questions.

## Features

- **500 SAT Words**: Practice with a comprehensive list of common SAT vocabulary words
- **Random Word Selection**: Words appear in random order for better learning
- **AI-Generated Questions**: Uses GPT-4o-mini to generate realistic multiple choice questions
- **Fast Performance**: Preloads next question in background for instant transitions
- **Example Sentences**: Each word includes a contextual sentence featuring Ramen (female) or Rio (male)
- **Smart Review System**: Words you get wrong are automatically saved and asked again later
- **Auto-Advance**: Automatically moves to the next question after 3 seconds
- **Progress Tracking**: Tracks which words you've answered and your correct/incorrect counts
- **No Repeats**: Words won't repeat until you've answered all 500
- **Beautiful UI**: Clean, modern interface with smooth animations

## Prerequisites

1. **Go**: Install Go 1.16 or later from [golang.org](https://golang.org/)
2. **OpenAI API Key**: Get your API key from [platform.openai.com/api-keys](https://platform.openai.com/api-keys)

## Setup

1. **Navigate to the project**:
   ```bash
   cd /Users/sraj/claude/sat-vocab
   ```

2. **Set your API key** (required) - Choose one option:

   **Option 1: Use a .env file (recommended)**
   ```bash
   cp .env.example .env
   # Then edit .env and add your API key
   ```

   Edit the `.env` file:
   ```
   OPENAI_API_KEY=your-actual-api-key-here
   ```

   **Option 2: Export environment variable**
   ```bash
   export OPENAI_API_KEY='your-api-key-here'
   ```

3. **Install dependencies**:
   ```bash
   go mod download
   ```

4. **Run the application**:
   ```bash
   go run .
   ```

5. **Open your browser** and navigate to:
   ```
   http://localhost:8080
   ```

## How It Works

1. The app selects a random SAT vocabulary word you haven't answered yet
2. You see an example sentence with the word and choose from 4 multiple choice definitions
3. Click "Submit Answer" to check if you're correct
4. The app shows the correct answer and explanation
5. If you get it wrong, the word is saved to review later
6. After 3 seconds, it automatically advances to the next random word
7. Words you've already answered won't appear again until you complete all 500

## Database

The app uses SQLite to store:
- The 500 SAT words
- Words you've already answered (to prevent repeats)
- Words you've gotten incorrect (for review)
- Your progress and statistics

The database file `sat_vocab.db` is created automatically when you first run the app.

**To reset and start over**: Delete the `sat_vocab.db` file and restart the app.

## Project Structure

```
sat-vocab/
├── main.go           # Main application entry point
├── database.go       # Database operations
├── llm.go           # OpenAI GPT-4o-mini API integration
├── handlers.go      # HTTP request handlers
├── words.go         # 500 SAT words
├── .env.example     # Example environment file
├── .env             # Your environment variables (create from .env.example)
├── .gitignore       # Git ignore file
├── templates/
│   └── index.html   # Main HTML page
├── static/
│   ├── style.css    # Styling
│   └── app.js       # Frontend JavaScript
└── sat_vocab.db     # SQLite database (created on first run)
```

## API Endpoints

- `GET /` - Main application page
- `GET /api/question?index=N` - Get question for word at index N
- `POST /api/submit` - Submit an answer
- `GET /api/progress` - Get current progress stats

## Tips

- Take your time reading each definition carefully
- Words you miss will come back for review, so don't worry about mistakes
- The app saves your progress automatically
- You can use the Back button to review previous questions and their answers

## Troubleshooting

**Error: "OPENAI_API_KEY not set"**
- Option 1: Make sure you created a `.env` file from `.env.example` and added your API key
- Option 2: Make sure you've exported your API key: `export OPENAI_API_KEY='your-key'`

**Database errors**
- Delete `sat_vocab.db` and restart the app to reset

**Questions not loading**
- Check your internet connection
- Verify your API key is valid in the `.env` file or environment
- Check the terminal for error messages

**".env file found" not showing**
- Make sure the `.env` file is in the same directory as `main.go`
- Make sure the file is named exactly `.env` (not `.env.txt`)

## License

Educational use only.
