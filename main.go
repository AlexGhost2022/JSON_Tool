package main

import (
	"fmt"
	"log"
	"net/http"
)

const htmlContent = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>JSON Formatter Pro</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background-color: #1e1e2e;
            color: #cdd6f4;
            padding: 30px;
            min-height: 100vh;
        }
        h1 { color: #89b4fa; text-align: center; margin-bottom: 10px; }
        .subtitle { text-align: center; color: #a6adc8; margin-bottom: 30px; font-size: 14px; }
        
        .workspace {
            max-width: 1400px;
            margin: 0 auto;
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        
        .panel {
            background: #313244;
            padding: 20px;
            border-radius: 12px;
            box-shadow: 0 4px 15px rgba(0,0,0,0.3);
            display: flex;
            flex-direction: column;
        }
        
        .panel-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 12px;
            padding-bottom: 12px;
            border-bottom: 1px solid #45475a;
        }
        .panel-title { color: #89b4fa; font-weight: 600; font-size: 14px; text-transform: uppercase; letter-spacing: 0.5px; }
        
        .textarea-wrapper { flex: 1; display: flex; flex-direction: column; min-height: 600px; }
        
        textarea {
            flex: 1;
            width: 100%;
            min-height: 550px;
            background: #181825;
            color: #cdd6f4;
            border: 1px solid #45475a;
            border-radius: 8px;
            padding: 15px;
            font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
            font-size: 13px;
            resize: none;
            line-height: 1.5;
        }
        textarea:focus { outline: 2px solid #89b4fa; border-color: transparent; }
        
        .toolbar {
            display: flex;
            gap: 8px;
            margin-top: 12px;
            flex-wrap: wrap;
            align-items: center;
        }
        
        button {
            padding: 8px 16px;
            border: none;
            border-radius: 6px;
            font-size: 13px;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.15s;
            display: flex;
            align-items: center;
            gap: 6px;
        }
        .btn-primary { background: #89b4fa; color: #1e1e2e; }
        .btn-primary:hover { background: #b4befe; }
        .btn-success { background: #a6e3a1; color: #1e1e2e; }
        .btn-success:hover { background: #94e2d5; }
        .btn-warning { background: #fab387; color: #1e1e2e; }
        .btn-warning:hover { background: #f9e2af; }
        .btn-danger { background: #f38ba8; color: #1e1e2e; }
        .btn-danger:hover { background: #eba0ac; }
        .btn-secondary { background: #45475a; color: #cdd6f4; }
        .btn-secondary:hover { background: #585b70; }
        
        input[type="text"] {
            padding: 8px 12px;
            background: #181825;
            color: #cdd6f4;
            border: 1px solid #45475a;
            border-radius: 6px;
            font-size: 13px;
            flex: 1;
            min-width: 120px;
        }
        input[type="text"]:focus { outline: 2px solid #89b4fa; border-color: transparent; }
        
        .tabs {
            display: flex;
            gap: 2px;
            margin-bottom: 12px;
        }
        .tab {
            padding: 8px 16px;
            background: #181825;
            color: #a6adc8;
            border: 1px solid #45475a;
            border-bottom: none;
            border-radius: 6px 6px 0 0;
            cursor: pointer;
            font-size: 13px;
            font-weight: 600;
            transition: all 0.15s;
        }
        .tab.active { background: #313244; color: #89b4fa; border-color: #89b4fa; }
        .tab:hover:not(.active) { color: #cdd6f4; }
        
        .tab-content { display: none; flex: 1; }
        .tab-content.active { display: block; }
        
        .raw-view {
            background: #181825;
            color: #cdd6f4;
            border: 1px solid #45475a;
            border-radius: 8px;
            padding: 15px;
            font-family: 'Consolas', 'Monaco', monospace;
            font-size: 13px;
            white-space: pre-wrap;
            overflow: auto;
            max-height: 600px;
            line-height: 1.5;
        }
        
        /* Tree View */
        .tree-view {
            background: #181825;
            border: 1px solid #45475a;
            border-radius: 8px;
            padding: 15px;
            overflow: auto;
            max-height: 600px;
            font-family: 'Consolas', 'Monaco', monospace;
            font-size: 13px;
        }
        .tree-node { margin-left: 20px; line-height: 1.6; }
        .tree-node.root { margin-left: 0; }
        .tree-key { color: #89b4fa; font-weight: 600; }
        .tree-string { color: #a6e3a1; cursor: pointer; }
        .tree-string:hover { background: #45475a; border-radius: 3px; }
        .tree-number { color: #fab387; cursor: pointer; }
        .tree-number:hover { background: #45475a; border-radius: 3px; }
        .tree-boolean { color: #cba6f7; font-weight: 600; }
        .tree-null { color: #f38ba8; font-style: italic; }
        .tree-bracket { color: #6c7086; }
        .tree-toggle {
            cursor: pointer;
            user-select: none;
            display: inline-block;
            width: 14px;
            color: #6c7086;
            font-size: 11px;
        }
        .tree-toggle:hover { color: #89b4fa; }
        .tree-children { margin-left: 8px; }
        .tree-children.collapsed { display: none; }
        .tree-summary { color: #6c7086; font-style: italic; font-size: 12px; }
        .tree-comma { color: #6c7086; }
        
        .status {
            position: fixed;
            top: 20px;
            right: 20px;
            padding: 12px 20px;
            border-radius: 8px;
            font-weight: 600;
            font-size: 14px;
            box-shadow: 0 4px 15px rgba(0,0,0,0.3);
            opacity: 0;
            transform: translateX(100px);
            transition: all 0.3s;
            z-index: 1000;
        }
        .status.show { opacity: 1; transform: translateX(0); }
        .status.success { background: #a6e3a1; color: #1e1e2e; }
        .status.error { background: #f38ba8; color: #1e1e2e; }
        
        .stats { color: #a6adc8; font-size: 12px; margin-top: 8px; }
        
        @media (max-width: 1100px) {
            .workspace { grid-template-columns: 1fr; }
        }
    </style>
</head>
<body>
    <h1>🚀 JSON Formatter Pro</h1>
    <p class="subtitle">Большое окно • Tree View с раскрытием • Копирование в один клик</p>
    
    <div class="workspace">
        <!-- Левая панель: ввод -->
        <div class="panel">
            <div class="panel-header">
                <span class="panel-title">📥 Исходный JSON</span>
                <span class="stats" id="inputStats">0 символов</span>
            </div>
            <div class="textarea-wrapper">
                <textarea id="jsonInput" placeholder='Вставь сюда JSON... Например:
{
  "name": "Санёк",
  "skills": ["Go", "JS", "Python"],
  "active": true
}'></textarea>
            </div>
            <div class="toolbar">
                <button class="btn-primary" onclick="formatJSON()">✨ Форматировать</button>
                <button class="btn-warning" onclick="minifyJSON()">📦 Минифицировать</button>
                <button class="btn-danger" onclick="clearInput()">🗑️ Очистить</button>
            </div>
        </div>
        
        <!-- Правая панель: результат -->
        <div class="panel">
            <div class="panel-header">
                <span class="panel-title">📤 Результат</span>
                <span class="stats" id="outputStats">—</span>
            </div>
            
            <div class="tabs">
                <div class="tab active" onclick="switchTab('tree')">🌳 Tree View</div>
                <div class="tab" onclick="switchTab('raw')">📄 Raw JSON</div>
            </div>
            
            <div id="treeTab" class="tab-content active">
                <div class="toolbar" style="margin-top: 0; margin-bottom: 10px;">
                    <button class="btn-secondary" onclick="expandAll()">➕ Развернуть всё</button>
                    <button class="btn-secondary" onclick="collapseAll()">➖ Свернуть всё</button>
                </div>
                <div class="tree-view" id="treeView">
                    <span style="color: #6c7086; font-style: italic;">Нажми "Форматировать", чтобы увидеть дерево</span>
                </div>
            </div>
            
            <div id="rawTab" class="tab-content">
                <div class="raw-view" id="rawView">
                    <span style="color: #6c7086; font-style: italic;">Нажми "Форматировать", чтобы увидеть JSON</span>
                </div>
            </div>
            
            <div class="toolbar" style="margin-top: 15px;">
                <input type="text" id="filename" value="data" placeholder="Имя файла">
                <span style="color: #a6adc8; margin-right: 5px;">.json</span>
                <button class="btn-success" onclick="downloadJSON()">⬇️ Скачать</button>
                <button class="btn-secondary" onclick="copyResult()">📋 Копировать</button>
            </div>
        </div>
    </div>
    
    <div id="status" class="status"></div>

    <script>
        let parsedData = null;
        let formattedString = '';
        
        // === Статус ===
        function showStatus(message, type) {
            const statusEl = document.getElementById('status');
            statusEl.textContent = message;
            statusEl.className = 'status show ' + type;
            setTimeout(() => { statusEl.classList.remove('show'); }, 2500);
        }
        
        // === Статистика ввода ===
        document.getElementById('jsonInput').addEventListener('input', function() {
            document.getElementById('inputStats').textContent = this.value.length + ' символов';
        });
        
        // === Форматирование ===
        function formatJSON() {
            const input = document.getElementById('jsonInput').value.trim();
            if (!input) {
                showStatus('⚠️ Введи JSON!', 'error');
                return;
            }
            try {
                parsedData = JSON.parse(input);
                formattedString = JSON.stringify(parsedData, null, 4);
                document.getElementById('rawView').textContent = formattedString;
                renderTree(parsedData);
                updateOutputStats();
                showStatus('✅ JSON отформатирован!', 'success');
            } catch (e) {
                showStatus('❌ Невалидный JSON: ' + e.message, 'error');
            }
        }
        
        // === Минификация ===
        function minifyJSON() {
            const input = document.getElementById('jsonInput').value.trim();
            if (!input) return;
            try {
                parsedData = JSON.parse(input);
                formattedString = JSON.stringify(parsedData);
                document.getElementById('rawView').textContent = formattedString;
                document.getElementById('jsonInput').value = formattedString;
                renderTree(parsedData);
                updateOutputStats();
                showStatus('📦 JSON минифицирован!', 'success');
            } catch (e) {
                showStatus('❌ Невалидный JSON: ' + e.message, 'error');
            }
        }
        
        // === Очистка ===
        function clearInput() {
            document.getElementById('jsonInput').value = '';
            document.getElementById('rawView').innerHTML = '<span style="color: #6c7086; font-style: italic;">Нажми "Форматировать", чтобы увидеть JSON</span>';
            document.getElementById('treeView').innerHTML = '<span style="color: #6c7086; font-style: italic;">Нажми "Форматировать", чтобы увидеть дерево</span>';
            document.getElementById('inputStats').textContent = '0 символов';
            document.getElementById('outputStats').textContent = '—';
            parsedData = null;
            formattedString = '';
            showStatus('🗑️ Очищено!', 'success');
        }
        
        // === Обновление статистики результата ===
        function updateOutputStats() {
            if (!parsedData) return;
            const count = countElements(parsedData);
            document.getElementById('outputStats').textContent = 
                formattedString.length + ' символов • ' + count + ' элементов';
        }
        
        function countElements(obj) {
            let count = 0;
            function traverse(value) {
                if (Array.isArray(value)) {
                    count += value.length;
                    value.forEach(traverse);
                } else if (value !== null && typeof value === 'object') {
                    count += Object.keys(value).length;
                    Object.values(value).forEach(traverse);
                }
            }
            traverse(obj);
            return count;
        }
        
        // === Переключение табов ===
        function switchTab(name) {
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));
            event.target.classList.add('active');
            document.getElementById(name + 'Tab').classList.add('active');
        }
        
        // === Tree View ===
        function renderTree(data) {
            const container = document.getElementById('treeView');
            container.innerHTML = '';
            const root = buildTreeNode(null, data, true);
            container.appendChild(root);
        }
        
        function buildTreeNode(key, value, isRoot = false) {
            const node = document.createElement('div');
            node.className = 'tree-node' + (isRoot ? ' root' : '');
            
            if (value === null) {
                node.innerHTML = (key !== null ? '<span class="tree-key">"' + escapeHtml(key) + '"</span>: ' : '') + '<span class="tree-null">null</span>';
                makeCopyable(node.querySelector('.tree-null') || node, 'null');
                return node;
            }
            
            const type = Array.isArray(value) ? 'array' : typeof value;
            
            if (type === 'array') {
                return buildCollapsible(node, key, value, '[', ']');
            } else if (type === 'object') {
                return buildCollapsible(node, key, value, '{', '}');
            } else {
                // Примитивные типы
                let display = '';
                let cls = '';
                if (type === 'string') {
                    display = '"' + escapeHtml(value) + '"';
                    cls = 'tree-string';
                } else if (type === 'number') {
                    display = value;
                    cls = 'tree-number';
                } else if (type === 'boolean') {
                    display = value;
                    cls = 'tree-boolean';
                }
                node.innerHTML = (key !== null ? '<span class="tree-key">"' + escapeHtml(key) + '"</span>: ' : '') + 
                                 '<span class="' + cls + '">' + display + '</span>';
                makeCopyable(node.querySelector('.' + cls), value);
                return node;
            }
        }
        
        function buildCollapsible(node, key, value, openBracket, closeBracket) {
            const isArray = Array.isArray(value);
            const entries = isArray ? value : Object.entries(value);
            const count = isArray ? value.length : Object.keys(value).length;
            
            // Заголовок с toggle
            const header = document.createElement('span');
            header.style.cursor = 'pointer';
            header.style.userSelect = 'none';
            
            const toggle = document.createElement('span');
            toggle.className = 'tree-toggle';
            toggle.textContent = '▼';
            
            const keySpan = key !== null ? '<span class="tree-key">"' + escapeHtml(key) + '"</span>: ' : '';
            const summary = document.createElement('span');
            summary.className = 'tree-summary';
            summary.style.display = 'none';
            summary.textContent = ' ' + count + (isArray ? ' items' : (count === 1 ? ' key' : ' keys'));
            
            header.innerHTML = keySpan + '<span class="tree-bracket">' + openBracket + '</span>';
            header.insertBefore(toggle, header.firstChild);
            header.appendChild(summary);
            node.appendChild(header);
            
            // Дети
            const children = document.createElement('div');
            children.className = 'tree-children';
            
            if (isArray) {
                value.forEach((item, idx) => {
                    const child = buildTreeNode(idx, item);
                    children.appendChild(child);
                });
            } else {
                for (const [k, v] of entries) {
                    const child = buildTreeNode(k, v);
                    children.appendChild(child);
                }
            }
            
            const closeSpan = document.createElement('div');
            closeSpan.innerHTML = '<span class="tree-bracket">' + closeBracket + '</span>';
            closeSpan.style.marginLeft = '20px';
            
            node.appendChild(children);
            node.appendChild(closeSpan);
            
            // Toggle handler
            header.addEventListener('click', (e) => {
                e.stopPropagation();
                const isCollapsed = children.classList.toggle('collapsed');
                toggle.textContent = isCollapsed ? '▶' : '▼';
                summary.style.display = isCollapsed ? 'inline' : 'none';
            });
            
            return node;
        }
        
        function escapeHtml(str) {
            if (typeof str !== 'string') return String(str);
            return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
        }
        
        function makeCopyable(element, value) {
            if (!element) return;
            element.style.cursor = 'pointer';
            element.title = 'Кликни, чтобы скопировать';
            element.addEventListener('click', (e) => {
                e.stopPropagation();
                const text = typeof value === 'string' ? value : String(value);
                navigator.clipboard.writeText(text).then(() => {
                    showStatus('📋 Скопировано: ' + (text.length > 30 ? text.slice(0, 30) + '...' : text), 'success');
                });
            });
        }
        
        // === Развернуть / Свернуть всё ===
        function expandAll() {
            document.querySelectorAll('.tree-children').forEach(el => el.classList.remove('collapsed'));
            document.querySelectorAll('.tree-toggle').forEach(el => el.textContent = '▼');
            document.querySelectorAll('.tree-summary').forEach(el => el.style.display = 'none');
            showStatus('➕ Всё развёрнуто', 'success');
        }
        
        function collapseAll() {
            document.querySelectorAll('.tree-children').forEach(el => el.classList.add('collapsed'));
            document.querySelectorAll('.tree-toggle').forEach(el => el.textContent = '▶');
            document.querySelectorAll('.tree-summary').forEach(el => el.style.display = 'inline');
            showStatus('➖ Всё свёрнуто', 'success');
        }
        
        // === Скачивание ===
        function downloadJSON() {
            if (!formattedString) {
                showStatus('⚠️ Сначала отформатируй JSON!', 'error');
                return;
            }
            let filename = document.getElementById('filename').value.trim() || 'data';
            if (!filename.toLowerCase().endsWith('.json')) filename += '.json';
            
            const blob = new Blob([formattedString], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            URL.revokeObjectURL(url);
            showStatus('⬇️ Файл "' + filename + '" скачан!', 'success');
        }
        
        // === Копирование результата ===
        function copyResult() {
            if (!formattedString) {
                showStatus('⚠️ Нечего копировать!', 'error');
                return;
            }
            navigator.clipboard.writeText(formattedString).then(() => {
                showStatus('📋 JSON скопирован в буфер обмена!', 'success');
            });
        }
    </script>
</body>
</html>`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(htmlContent))
	})

	port := "8080"
	fmt.Println("==================================================")
	fmt.Println("✅ JSON Formatter Pro запущен!")
	fmt.Println("🌐 Открой браузер по адресу: http://localhost:" + port)
	fmt.Println("💡 Чтобы остановить сервер, нажми Ctrl+C")
	fmt.Println("==================================================")
	
	log.Fatal(http.ListenAndServe(":"+port, nil))
}