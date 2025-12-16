// State management
let selectedOptionIndex = null;
let currentQuestion = null;
let answered = false;
let autoAdvanceTimer = null;
let isLoading = false;

// DOM elements
const wordDisplay = document.getElementById('wordDisplay');
const exampleSentence = document.getElementById('exampleSentence');
const optionsContainer = document.getElementById('optionsContainer');
const feedback = document.getElementById('feedback');
const feedbackMessage = document.getElementById('feedbackMessage');
const feedbackExplanation = document.getElementById('feedbackExplanation');
const skipBtn = document.getElementById('skipBtn');
const submitBtn = document.getElementById('submitBtn');
const nextBtn = document.getElementById('nextBtn');
const progressFill = document.getElementById('progressFill');
const progressText = document.getElementById('progressText');
const scoreText = document.getElementById('scoreText');
const reviewText = document.getElementById('reviewText');

// Initialize
console.log('App initializing...');
loadQuestion();
updateProgress();

// Event listeners
console.log('Adding event listeners...');
skipBtn.addEventListener('click', skipQuestion);
submitBtn.addEventListener('click', submitAnswer);
nextBtn.addEventListener('click', nextQuestion);
console.log('Initialization complete');

async function loadQuestion() {
    // Prevent multiple simultaneous loads
    if (isLoading) {
        console.log('Already loading a question, skipping...');
        return;
    }

    isLoading = true;

    // Clear any pending auto-advance timer
    if (autoAdvanceTimer) {
        console.log('Clearing auto-advance timer');
        clearTimeout(autoAdvanceTimer);
        autoAdvanceTimer = null;
    }

    try {
        const response = await fetch(`/api/question`);
        const data = await response.json();

        if (data.completed) {
            isLoading = false;
            showCompletion();
            return;
        }

        currentQuestion = data.question;
        answered = false;
        selectedOptionIndex = null;

        // Update display
        wordDisplay.textContent = currentQuestion.word;
        exampleSentence.textContent = currentQuestion.example_sentence || '';
        renderOptions();
        resetFeedback();
        resetButtons();

        // Show review badge if applicable
        if (data.is_review) {
            reviewText.style.display = 'inline-block';
        } else {
            reviewText.style.display = 'none';
        }

        // Update progress
        const answeredCount = data.answered_count || 0;
        const totalWords = data.total_words || 500;
        const progress = (answeredCount / totalWords) * 100;
        progressFill.style.width = `${progress}%`;
        progressText.textContent = `Progress: ${answeredCount} of ${totalWords} words`;

        isLoading = false;

    } catch (error) {
        console.error('Error loading question:', error);
        wordDisplay.textContent = 'Error loading question';
        feedbackMessage.textContent = 'Failed to load question. Please check if OPENAI_API_KEY is set.';
        feedback.style.display = 'block';
        feedback.className = 'feedback incorrect';
        isLoading = false;
    }
}

function renderOptions() {
    optionsContainer.innerHTML = '';

    currentQuestion.options.forEach((option, index) => {
        const optionDiv = document.createElement('div');
        optionDiv.className = 'option';
        optionDiv.innerHTML = `
            <span class="option-label">${String.fromCharCode(65 + index)}.</span>
            <span class="option-text">${option}</span>
        `;

        optionDiv.addEventListener('click', () => selectOption(index));
        optionsContainer.appendChild(optionDiv);
    });
}

function selectOption(index) {
    if (answered) return;

    selectedOptionIndex = index;

    // Update UI
    const options = document.querySelectorAll('.option');
    options.forEach((opt, i) => {
        if (i === index) {
            opt.classList.add('selected');
        } else {
            opt.classList.remove('selected');
        }
    });

    submitBtn.disabled = false;
}

async function submitAnswer() {
    if (selectedOptionIndex === null || answered) return;

    try {
        const response = await fetch('/api/submit', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                selected_index: selectedOptionIndex,
            }),
        });

        const result = await response.json();
        answered = true;

        // Update UI
        const options = document.querySelectorAll('.option');
        options.forEach((opt, i) => {
            opt.classList.add('disabled');
            if (i === result.correct_index) {
                opt.classList.add('correct');
            } else if (i === selectedOptionIndex && !result.correct) {
                opt.classList.add('incorrect');
            }
        });

        // Show feedback
        feedback.style.display = 'block';
        if (result.correct) {
            feedback.className = 'feedback correct';
            feedbackMessage.textContent = '✓ Correct!';
        } else {
            feedback.className = 'feedback incorrect';
            feedbackMessage.textContent = '✗ Incorrect';
        }
        feedbackExplanation.textContent = result.explanation;

        // Update buttons
        skipBtn.style.display = 'none';
        submitBtn.style.display = 'none';
        nextBtn.style.display = 'inline-block';

        // Update score
        updateProgress();

        // Auto-advance to next question after 3 seconds
        console.log('Setting auto-advance timer for 3 seconds');
        autoAdvanceTimer = setTimeout(() => {
            console.log('Auto-advance timer triggered, loading next question');
            nextQuestion();
        }, 3000);

    } catch (error) {
        console.error('Error submitting answer:', error);
        alert('Failed to submit answer. Please try again.');
    }
}

function skipQuestion() {
    console.log('skipQuestion() called');

    if (answered) return; // Already answered, can't skip

    // Just load the next question without submitting
    loadQuestion();
}

function nextQuestion() {
    console.log('nextQuestion() called');

    // Clear timer if user clicks Next before auto-advance
    if (autoAdvanceTimer) {
        console.log('Clearing auto-advance timer in nextQuestion');
        clearTimeout(autoAdvanceTimer);
        autoAdvanceTimer = null;
    }

    loadQuestion();
}

function resetFeedback() {
    feedback.style.display = 'none';
    feedbackMessage.textContent = '';
    feedbackExplanation.textContent = '';
}

function resetButtons() {
    skipBtn.style.display = 'inline-block';
    submitBtn.style.display = 'inline-block';
    submitBtn.disabled = true;
    nextBtn.style.display = 'none';
}

async function updateProgress() {
    try {
        const response = await fetch('/api/progress');
        const data = await response.json();

        scoreText.textContent = `Correct: ${data.total_correct} | Incorrect: ${data.total_incorrect}`;

        if (data.incorrect_count > 0) {
            reviewText.textContent = `${data.incorrect_count} words to review`;
        }
    } catch (error) {
        console.error('Error updating progress:', error);
    }
}

function showCompletion() {
    wordDisplay.textContent = '🎉 Congratulations!';
    optionsContainer.innerHTML = `
        <div style="text-align: center; padding: 40px;">
            <h2>You've completed all the words!</h2>
            <p style="margin-top: 20px; color: #666;">
                Great job on completing the SAT vocabulary practice.
            </p>
        </div>
    `;
    submitBtn.style.display = 'none';
    nextBtn.style.display = 'none';
}
