document.addEventListener('DOMContentLoaded', function() {
    const searchForm = document.getElementById('search-form');
    const resultsContainer = document.getElementById('results');
    const searchHistory = document.getElementById('search-history');
    const songNameInput = document.getElementById('songName');
    const artistInput = document.getElementById('artist');

    // 加载搜索历史
    loadSearchHistory();

    // 清空结果按钮事件
    document.getElementById('clear-results').addEventListener('click', clearResults);

    // 表单提交事件
    searchForm.addEventListener('submit', function(e) {
        e.preventDefault();
        const songName = songNameInput.value.trim();
        const artist = artistInput.value.trim();

        if (songName) {
            searchMusic(songName, artist);
            // 保存搜索历史
            saveSearchHistory(songName, artist);
        }
    });

    // 搜索音乐
    function searchMusic(songName, artist) {
        // Show loading indicator
        const loadingIndicator = document.createElement('div');
        loadingIndicator.className = 'loading';
        loadingIndicator.textContent = 'Loading...';
        resultsContainer.appendChild(loadingIndicator);

        let url = `/music/info?songName=${encodeURIComponent(songName)}`;
        if (artist) {
            url += `&artist=${encodeURIComponent(artist)}`;
        }

        fetch(url)
            .then(response => response.json())
            .then(data => {
                // 移除加载指示器
                loadingIndicator.remove();
                
                if (data.success && data.data) {
                    displayResult(data.data);
                } else {
                    const errorElement = document.createElement('p');
                    errorElement.className = 'error';
                    errorElement.textContent = 'No music information found';
                    resultsContainer.appendChild(errorElement);
                }
            })
            .catch(error => {
                console.error('Error:', error);
                // 移除加载指示器
                loadingIndicator.remove();
                
                const errorElement = document.createElement('p');
                    errorElement.className = 'error';
                    errorElement.textContent = 'Request failed, please try again later';
                    resultsContainer.appendChild(errorElement);
            });
    }

    // 清空结果
    function clearResults() {
        resultsContainer.innerHTML = '';
    }

    // 显示结果
    function displayResult(musicInfo) {
        const card = document.createElement('div');
        card.className = 'result-card';

        // 构建卡片内容
        let cardContent = `
            <h3>${musicInfo.song_name}</h3>
            <p><strong>Artist:</strong> ${musicInfo.artist}</p>
            <p><strong>Album:</strong> ${musicInfo.album}</p>
        `;

        // 添加封面图片
        if (musicInfo.cover_url) {
            cardContent += `<img src="${musicInfo.cover_url}" alt="${musicInfo.song_name} 封面">`;
        } else {
            cardContent += `<div class="no-cover"><p>No cover image</p></div>`;
        }

        // Add other information
        cardContent += `
            <p><strong>Duration:</strong> ${formatDuration(musicInfo.duration)}</p>
            <p><strong>Release Date:</strong> ${musicInfo.release_date || 'Unknown'}</p>
        `;

        // Add genres
        if (musicInfo.genres && musicInfo.genres.length > 0) {
            cardContent += `<p><strong>Genres:</strong> ${musicInfo.genres.join(', ')}</p>`;
        }

        // Add lyrics
        if (musicInfo.lyrics) {
            cardContent += `<div class="lyrics"><strong>Lyrics:</strong> ${truncateLyrics(musicInfo.lyrics)}</div>`;
        }

        card.innerHTML = cardContent;
        // 将新卡片添加到容器开头，实现最新查询结果排第一
        if (resultsContainer.firstChild) {
            resultsContainer.insertBefore(card, resultsContainer.firstChild);
        } else {
            resultsContainer.appendChild(card);
        }
    }

    // Format duration (seconds to min:sec)
    function formatDuration(seconds) {
        if (!seconds) return 'Unknown';
        const mins = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${mins}:${secs < 10 ? '0' : ''}${secs}`;
    }

    // 截断歌词长度
    function truncateLyrics(lyrics) {
        if (lyrics.length > 100) {
            return lyrics.substring(0, 100) + '...';
        }
        return lyrics;
    }

    // 保存搜索历史
    function saveSearchHistory(songName, artist) {
        let history = JSON.parse(localStorage.getItem('musicSearchHistory') || '[]');
        const searchItem = {
            songName,
            artist,
            timestamp: new Date().getTime()
        };

        // 避免重复添加
        const isDuplicate = history.some(item => 
            item.songName === songName && item.artist === artist
        );

        if (!isDuplicate) {
            history.unshift(searchItem);
            // 最多保留10条历史记录
            if (history.length > 10) {
                history = history.slice(0, 10);
            }
            localStorage.setItem('musicSearchHistory', JSON.stringify(history));
            loadSearchHistory();
        }
    }

    // 加载搜索历史
    function loadSearchHistory() {
        searchHistory.innerHTML = '';
        const history = JSON.parse(localStorage.getItem('musicSearchHistory') || '[]');

        history.forEach(item => {
            const li = document.createElement('li');
            let text = item.songName;
            if (item.artist) {
                text += ` (${item.artist})`;
            }
            li.textContent = text;
            li.addEventListener('click', function() {
                songNameInput.value = item.songName;
                artistInput.value = item.artist || '';
                searchMusic(item.songName, item.artist);
            });
            searchHistory.appendChild(li);
        });
    }
});