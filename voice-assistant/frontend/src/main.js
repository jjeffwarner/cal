import './style.css';
import { StartRecording, StopRecordingAndProcess, ClearHistory } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

const talkBtn = document.getElementById('talk-btn');
const clearBtn = document.getElementById('clear-btn');
const conversation = document.getElementById('conversation');
const statusText = document.getElementById('status-text');
const statusDot = document.getElementById('status-dot');

let currentAssistantBubble = null;

// ── Push-to-talk ──────────────────────────────────────────────────────────────
function startTalk() {
    talkBtn.classList.add('active');
    StartRecording();
}

function stopTalk() {
    talkBtn.classList.remove('active');
    StopRecordingAndProcess();
}

talkBtn.addEventListener('mousedown', startTalk);
talkBtn.addEventListener('mouseup', stopTalk);
talkBtn.addEventListener('mouseleave', (e) => {
    if (e.buttons & 1) stopTalk(); // released outside button
});

// Spacebar shortcut
document.addEventListener('keydown', (e) => {
    if (e.code === 'Space' && e.target === document.body && !e.repeat) {
        e.preventDefault();
        startTalk();
    }
});
document.addEventListener('keyup', (e) => {
    if (e.code === 'Space') stopTalk();
});

clearBtn.addEventListener('click', () => {
    ClearHistory();
    conversation.innerHTML = '';
    currentAssistantBubble = null;
});

// ── Wails events ──────────────────────────────────────────────────────────────
EventsOn('status', (s) => {
    statusText.textContent = s.charAt(0).toUpperCase() + s.slice(1);
    statusDot.className = s;
});

EventsOn('user-message', (text) => {
    const bubble = document.createElement('div');
    bubble.className = 'bubble user';
    bubble.textContent = text;
    conversation.appendChild(bubble);
    conversation.scrollTop = conversation.scrollHeight;
    currentAssistantBubble = null;
});

EventsOn('assistant-token', (token) => {
    if (!currentAssistantBubble) {
        currentAssistantBubble = document.createElement('div');
        currentAssistantBubble.className = 'bubble assistant';
        conversation.appendChild(currentAssistantBubble);
    }
    currentAssistantBubble.textContent += token;
    conversation.scrollTop = conversation.scrollHeight;
});

EventsOn('error', (msg) => {
    const el = document.createElement('div');
    el.className = 'bubble error';
    el.textContent = '⚠ ' + msg;
    conversation.appendChild(el);
    conversation.scrollTop = conversation.scrollHeight;
    currentAssistantBubble = null;
    statusDot.className = 'ready';
    statusText.textContent = 'Ready';
});