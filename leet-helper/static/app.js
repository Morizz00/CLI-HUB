// Leet-Helper Web App JavaScript

// Global variables
let problems = [];
let currentProblem = null;

// DOM elements
const form = document.getElementById('solveForm');
const loading = document.getElementById('loading');
const result = document.getElementById('result');
const submitBtn = document.getElementById('submitBtn');
const historySection = document.getElementById('historySection');

// Initialize app when DOM is loaded
document.addEventListener('DOMContentLoaded', function() {
    initializeApp();
});

//
function initializeApp() {
    console.log('Leet-Helper app initialized');
    
    
    setupEventListeners();
    
    // Load problem history
    loadProblemHistory();
    
    // TODO: Add any other initialization code here
}

// Set up event listeners
function setupEventListeners() {
    // Form submission
    form.addEventListener('submit', handleFormSubmit);
    
    // TODO: Add more event listeners here
    // - Language change detection
    // - Problem name validation
    // - Keyboard shortcuts
}

// Handle form submission
async function handleFormSubmit(e) {
    e.preventDefault();
    
    const problem = document.getElementById('problem').value;
    const language = document.getElementById('language').value;
    
    // Validate input
    if (!problem.trim()) {
        showError('Please enter a problem name');
        return;
    }
    
    // Show loading state
    showLoading();
    
    try {
        const response = await fetch('/solve', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                problem: problem,
                language: language
            })
        });
        
        const data = await response.json();
        
        // Hide loading
        hideLoading();
        
        if (data.success) {
            showSuccess(data);
            addToHistory(data);
        } else {
            showError(data.error);
        }
    } catch (error) {
        hideLoading();
        showError('Network error: Failed to connect to server');
        console.error('Error:', error);
    }
}


function showLoading() {
    loading.style.display = 'block';
    result.style.display = 'none';
    submitBtn.disabled = true;
    submitBtn.textContent = 'Generating...';
}


function hideLoading() {
    loading.style.display = 'none';
    submitBtn.disabled = false;
    submitBtn.textContent = 'Generate Solution';
}


function showSuccess(data) {
    result.style.display = 'block';
    result.innerHTML = `
        <div class="result">
            <h3>Solution Generated Successfully!</h3>
            <p><strong>Problem:</strong> ${data.problem}</p>
            <p><strong>Language:</strong> ${data.language}</p>
            <div class="code">${data.code}</div>
            <button class="copy-btn" onclick="copyToClipboard('${escapeHtml(data.code)}')">Copy Code</button>
        </div>
    `;
}

// Show error message
function showError(message) {
    result.style.display = 'block';
    result.innerHTML = `
        <div class="result error">
            <h3>Error</h3>
            <p>${message}</p>
        </div>
    `;
}

// Copy code to clipboard
function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(() => {
        const btn = event.target;
        const originalText = btn.textContent;
        btn.textContent = 'Copied!';
        btn.classList.add('copied');
        
        setTimeout(() => {
            btn.textContent = originalText;
            btn.classList.remove('copied');
        }, 2000);
    }).catch(err => {
        console.error('Failed to copy: ', err);
        alert('Failed to copy to clipboard');
    });
}

// Escape HTML to prevent XSS
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Load problem history from server
async function loadProblemHistory() {
    try {
        const response = await fetch('/problems');
        problems = await response.json();
        displayHistory();
    } catch (error) {
        console.error('Failed to load history:', error);
    }
}

// Display problem history
function displayHistory() {
    if (!historySection) return;
    
    if (problems.length === 0) {
        historySection.innerHTML = '<p>No problems solved yet. Generate your first solution!</p>';
        return;
    }
    
    const historyHtml = problems.map(problem => `
        <div class="history-item" onclick="loadProblem(${problem.id})">
            <h4>${problem.name}</h4>
            <p>${problem.language} • ${new Date(problem.created_at).toLocaleDateString()}</p>
        </div>
    `).join('');
    
    historySection.innerHTML = `
        <h3>Recent Problems</h3>
        ${historyHtml}
    `;
}

// Add new problem to history
function addToHistory(data) {
    // Create a proper problem object with all required fields
    const problem = {
        id: Date.now(), // Simple ID generation
        name: data.problem || 'Unknown Problem',
        language: data.language,
        code: data.code,
        created_at: new Date().toISOString()
    };
    
    problems.push(problem);
    displayHistory();
    saveToLocalStorage('problems', problems);
    console.log('Added to history:', problem);
}

// Load a problem from history
function loadProblem(problemId) {
   loadProblemFromHistory(problemId);
   displayHistory();
   saveToLocalStorage('problems', problems);
    console.log('TODO: Load problem', problemId);
}

// Save data to browser storage
function saveToLocalStorage(key, data) {
    try {
        localStorage.setItem(key, JSON.stringify(data));
        console.log(`Saved ${key} to localStorage`);
    } catch (error) {
        console.error('Failed to save to localStorage:', error);
    }
}

// Load data from browser storage
function loadFromLocalStorage(key) {
    try {
        const data = localStorage.getItem(key);
        return data ? JSON.parse(data) : null;
    } catch (error) {
        console.error('Failed to load from localStorage:', error);
        return null;
    }
}

// Load a problem from history by ID
function loadProblemFromHistory(problemId) {
    const problem = problems.find(p => p.id === problemId);
    if (problem) {
        // Fill the form with problem details
        document.getElementById('problem').value = problem.name;
        document.getElementById('language').value = problem.language;
        
        // Show the code
        showSuccess(problem);
        
        console.log('Loaded problem:', problem.name);
    } else {
        console.error('Problem not found:', problemId);
    }
}
