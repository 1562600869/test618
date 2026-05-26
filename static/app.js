document.addEventListener('DOMContentLoaded', function() {
    initTabs();
    loadWords();
    initAddForm();
    initSearch();
});

function getLikedWordIds() {
    const match = document.cookie.match(/liked_word_ids=([^;]+)/);
    if (!match) return [];
    try {
        return JSON.parse(decodeURIComponent(match[1]));
    } catch {
        return [];
    }
}

function setLikedWordIds(ids) {
    document.cookie = `liked_word_ids=${encodeURIComponent(JSON.stringify(ids))}; path=/; max-age=31536000`;
}

function isWordLiked(id) {
    return getLikedWordIds().includes(id);
}

function initTabs() {
    const tabBtns = document.querySelectorAll('.tab-btn');
    const tabContents = document.querySelectorAll('.tab-content');

    tabBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const tabId = btn.dataset.tab;
            
            tabBtns.forEach(b => b.classList.remove('active'));
            tabContents.forEach(c => c.classList.remove('active'));
            
            btn.classList.add('active');
            document.getElementById(tabId).classList.add('active');

            if (tabId === 'quiz') {
                nextQuiz();
            }
        });
    });
}

async function loadWords(search = '') {
    try {
        const url = search ? `/api/words?search=${encodeURIComponent(search)}` : '/api/words';
        const response = await fetch(url);
        const words = await response.json();
        renderWords(words);
    } catch (error) {
        console.error('Error loading words:', error);
    }
}

function renderWords(words) {
    const wordList = document.getElementById('wordList');
    const likedIds = getLikedWordIds();
    
    if (words.length === 0) {
        wordList.innerHTML = `
            <div class="empty-state">
                <p>还没有单词，快去添加第一个吧！</p>
            </div>
        `;
        return;
    }

    wordList.innerHTML = words.map(word => {
        const liked = likedIds.includes(word.id);
        return `
        <div class="word-card">
            <div class="word-header">
                <span class="word-title">${escapeHtml(word.word)}</span>
            </div>
            <p class="word-meaning">${escapeHtml(word.meaning)}</p>
            ${word.example ? `<p class="word-example">${escapeHtml(word.example)}</p>` : ''}
            <div class="word-footer">
                <span class="added-by">由 ${escapeHtml(word.added_by)} 添加</span>
                <button class="like-btn ${liked ? 'liked' : ''}" onclick="likeWord(${word.id}, this)">
                    <span class="heart">❤️</span>
                    <span class="like-count">${word.likes}</span>
                </button>
            </div>
        </div>
    `}).join('');
}

function initAddForm() {
    const form = document.getElementById('addForm');
    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const word = document.getElementById('wordInput').value.trim();
        const meaning = document.getElementById('meaningInput').value.trim();
        const example = document.getElementById('exampleInput').value.trim();
        const addedBy = document.getElementById('addedByInput').value.trim();

        try {
            const response = await fetch('/api/words', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    word,
                    meaning,
                    example,
                    added_by: addedBy
                })
            });

            if (response.ok) {
                form.reset();
                alert('单词添加成功！');
                loadWords();
                document.querySelector('[data-tab="list"]').click();
            } else {
                alert('添加失败，请检查必填项');
            }
        } catch (error) {
            console.error('Error adding word:', error);
            alert('添加失败，请重试');
        }
    });
}

function initSearch() {
    const searchInput = document.getElementById('searchInput');
    searchInput.addEventListener('keyup', (e) => {
        if (e.key === 'Enter') {
            searchWords();
        }
    });
}

function searchWords() {
    const searchInput = document.getElementById('searchInput');
    loadWords(searchInput.value.trim());
}

async function likeWord(id, btn) {
    try {
        const likedIds = getLikedWordIds();
        const isLiked = likedIds.includes(id);
        const method = isLiked ? 'DELETE' : 'POST';
        
        const response = await fetch(`/api/words/${id}/like`, {
            method: method
        });
        const data = await response.json();
        btn.querySelector('.like-count').textContent = data.likes;
        
        if (isLiked) {
            const newIds = likedIds.filter(i => i !== id);
            setLikedWordIds(newIds);
            btn.classList.remove('liked');
        } else {
            likedIds.push(id);
            setLikedWordIds(likedIds);
            btn.classList.add('liked');
        }
    } catch (error) {
        console.error('Error toggling like:', error);
    }
}

let currentQuizWord = null;

async function nextQuiz() {
    try {
        const url = currentQuizWord 
            ? `/api/words/random?exclude_id=${currentQuizWord.id}`
            : '/api/words/random';
        const response = await fetch(url);
        if (!response.ok) {
            document.getElementById('quizWord').textContent = '暂无单词';
            document.getElementById('quizMeaning').textContent = '请先添加一些单词';
            document.getElementById('quizExample').textContent = '';
            document.getElementById('quizAddedBy').textContent = '';
            return;
        }
        
        currentQuizWord = await response.json();
        
        document.getElementById('quizWord').textContent = currentQuizWord.word;
        document.getElementById('quizMeaning').textContent = currentQuizWord.meaning;
        document.getElementById('quizExample').textContent = currentQuizWord.example || '';
        document.getElementById('quizAddedBy').textContent = `由 ${currentQuizWord.added_by} 添加`;
        
        document.getElementById('flashcard').classList.remove('flipped');
    } catch (error) {
        console.error('Error loading quiz:', error);
    }
}

function flipCard() {
    if (currentQuizWord) {
        document.getElementById('flashcard').classList.toggle('flipped');
    }
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
