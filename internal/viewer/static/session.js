// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// The token breakdown table overflows its scroll wrapper on narrow screens;
// make that wrapper an arrow-key reachable region like the list-page tables.
ocrArrowScroll(document.querySelector(".token-breakdown-body"));

// Legacy sessions contain single-language prose. Only translate visible text
// with an installed language pack, never sending the report off device.
(function () {
    const report = document.querySelector('#call-chains');
    if (!report) return;
    const findings = document.querySelectorAll('[data-finding-original]');
    const fields = [...report.querySelectorAll('[data-chain-original]'), ...findings];
    if (!fields.length) return;
    const note = report.querySelector('[data-chain-language-note]');
    const findingNote = document.querySelector('[data-finding-language-note]');
    if (!window.IntersectionObserver) {
        note.hidden = fields.length === findings.length;
        if (findings.length) findingNote.hidden = false;
        return;
    }
    const language = () => document.documentElement.lang === 'en' ? 'en' : 'zh';
    const translators = new Map();
    const translations = new Map();
    const visible = new Set();
    const originals = new WeakMap();

    async function translator(sourceLanguage, targetLanguage) {
        const options = {sourceLanguage, targetLanguage};
        if (!window.Translator || await window.Translator.availability(options) !== 'available') return null;
        return window.Translator.create(options);
    }

    async function translate(text, target, field, hint) {
        const source = /\p{Script=Han}/u.test(text) ? 'zh' : 'en';
        if (!text.trim() || source === target) return text;
        hint.hidden = false;
        if (!translators.has(target)) translators.set(target, translator(source, target).catch(() => null));
        const local = await translators.get(target);
        if (!local || language() !== target || !visible.has(field)) return text;
        if (!translations.has(text)) translations.set(text, local.translate(text).catch(() => text));
        return (await translations.get(text)) || text;
    }

    // Older reports sometimes have Chinese labels but English values.
    const headings = {
        '标题': 'Title', '风险等级': 'Severity', '问题类型': 'Category', '问题来源': 'Origin',
        '代码位置': 'Location', '接口信息': 'API', '问题描述': 'Description', '影响分析': 'Impact',
        '修复方案': 'Fix', '修复后代码': 'Fixed code', '验证方式': 'Verification', '需确认事项': 'Pending confirmation',
    };
    const literal = new Set(['Severity', 'Category', 'Location', 'API', 'Fixed code']);
    async function findingText(text, target, field) {
        const lines = text.split('\n');
        let preserve = false, fence = '';
        const result = await Promise.all(lines.map(async line => {
            const marker = /^\s*(`{3,}|~{3,})/.exec(line);
            if (fence) {
                if (line.trim().startsWith(fence)) fence = '';
                return line;
            }
            if (marker) {
                fence = marker[1];
                return line;
            }
            const match = /^([^：:]+)[：:]\s*(.*)$/.exec(line);
            if (!match || !Object.hasOwn(headings, match[1])) {
                if (preserve) return line;
                return translate(line, target, field, findingNote);
            }
            const [, label, value] = match;
            preserve = literal.has(headings[label]);
            const heading = target === 'en' ? headings[label] + ': ' : label + '：';
            if (value === '无' || value === 'None') return heading + (target === 'en' ? 'None' : '无');
            if (preserve) return heading + value;
            return heading + await translate(value, target, field, findingNote);
        }));
        return result.join('\n');
    }

    async function display(field) {
        const target = language();
        const text = originals.get(field);
        const result = field.hasAttribute('data-finding-original')
            ? await findingText(text, target, field)
            : await translate(text, target, field, note);
        if (language() === target && result) field.firstChild.data = result;
    }

    const observer = new window.IntersectionObserver(entries => {
        for (const entry of entries) {
            if (!entry.isIntersecting) {
                visible.delete(entry.target);
                continue;
            }
            visible.add(entry.target);
            display(entry.target);
        }
    });
    for (const field of fields) {
        originals.set(field, field.textContent);
        observer.observe(field);
    }
    document.querySelector('[data-language-switch]').addEventListener('change', () => {
        note.hidden = true;
        if (findingNote) findingNote.hidden = true;
        fields.forEach(field => { field.firstChild.data = originals.get(field); });
        visible.forEach(display);
    });
})();

document.querySelectorAll('.response-text').forEach(function(el) {
    const text = el.textContent;
    const esc = function(s) {
        return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
                .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    };
    const codeBlocks = [];
    let html = esc(text);
    html = html.replace(/```(\w*)\n([\s\S]*?)```/g, function(_, lang, code) {
        codeBlocks.push(code.replace(/^\n|\n$/g, ''));
        return '%%CODEBLOCK_' + (codeBlocks.length - 1) + '%%';
    });
    html = html
        .replace(/`([^`]+)`/g, '<code class="inline-code">$1</code>')
        .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
        .replace(/^### (.+)$/gm, '<div class="md-h3">$1</div>')
        .replace(/^## (.+)$/gm, '<div class="md-h2">$1</div>')
        .replace(/^# (.+)$/gm, '<div class="md-h1">$1</div>')
        .replace(/^[-*] (.+)$/gm, '<div class="md-li">&bull; $1</div>')
        .replace(/\n{2,}/g, '<br><br>')
        .replace(/\n/g, '<br>');
    codeBlocks.forEach(function(code, i) {
        html = html.replace('%%CODEBLOCK_' + i + '%%', function() {
            return '<pre class="code-block"><code>' + code + '</code></pre>';
        });
    });
    el.innerHTML = html;
});

const analysisProse = document.querySelector('.analysis-prose');
const citations = new Map(Array.from(document.querySelectorAll('#evidence-index [data-observation-id]'), link => [link.dataset.observationId, link.href]));
if (analysisProse && citations.size) {
    const walker = document.createTreeWalker(analysisProse, NodeFilter.SHOW_TEXT);
    const nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    nodes.forEach(node => {
        if (node.parentElement.closest('a, pre')) return;
        const pieces = node.textContent.split(/(\[\[obs-\d+\]\])/g);
        if (pieces.length < 2) return;
        node.replaceWith(...pieces.map(piece => {
            const id = piece.slice(2, -2);
            const url = citations.get(id);
            if (!piece.startsWith('[[') || !url) return piece;
            const link = document.createElement('a');
            link.href = url;
            link.className = 'evidence-citation';
            link.textContent = `[${Number(id.slice(4))}]`;
            link.title = `View evidence ${id}`;
            link.setAttribute('aria-label', link.title);
            return link;
        }));
    });
}

(function() {
    const filters = Array.from(document.querySelectorAll('.comment-filter-chip[data-filter-kind]'));
    const groups = Array.from(document.querySelectorAll('.comment-file-group'));
    const emptyState = document.querySelector('[data-comment-filter-empty]');
    const hideMarkedToggle = document.querySelector('[data-hide-marked]');
    const marksCount = document.querySelector('[data-marks-count]');
    const clearAllButton = document.querySelector('[data-clear-all-marks]');

    if (filters.length === 0 || groups.length === 0) {
        return;
    }

    const search = document.querySelector('[data-comment-search]');
    let query = '';
    let activeSeverity = 'all';
    let activeCategory = 'all';
    let activeMark = 'all';

    // localStorage throws when storage is unavailable (private browsing with
    // quota exceeded, storage disabled by policy); the toggle then just uses
    // its default instead of taking the whole feature down.
    function storedHideMarked() {
        try {
            return (localStorage.getItem('ocr-viewer-hide-marked') || '1') === '1';
        } catch (_) {
            return true;
        }
    }

    function storeHideMarked(value) {
        try {
            localStorage.setItem('ocr-viewer-hide-marked', value ? '1' : '0');
        } catch (_) {
            // Nothing to persist without storage; the in-page toggle still works.
        }
    }

    // Hide-marked is presentation, not data: the default (on) matches the
    // mark-and-hide workflow, and the choice persists per browser only.
    let hideMarked = hideMarkedToggle ? storedHideMarked() : false;

    function matchesFilters(card) {
        return (!query || (card.textContent + ' ' + card.closest('.comment-file-group').querySelector('[data-copy-path]').dataset.copyPath).toLowerCase().includes(query)) && (activeSeverity === 'all' || card.dataset.severity === activeSeverity) &&
            (activeCategory === 'all' || card.dataset.category === activeCategory);
    }

    function cardMatches(card) {
        const marked = Boolean(card.dataset.mark);
        const markMatches = activeMark === 'all' || (activeMark === 'unmarked' ? !marked : card.dataset.mark === activeMark);
        // Explicit status filters take priority without changing the saved preference.
        const hideMarkedMatches = activeMark !== 'all' || !hideMarked || !marked;
        return markMatches && hideMarkedMatches && matchesFilters(card);
    }

    function updateFilterState() {
        filters.forEach(function(filter) {
            const kind = filter.dataset.filterKind;
            const selectedValue = { severity: activeSeverity, category: activeCategory, mark: activeMark }[kind];
            const isActive = selectedValue === filter.dataset.filterValue;
            filter.classList.toggle('is-active', isActive);
            filter.setAttribute('aria-pressed', String(isActive));
        });

        findingsPager.refresh();
        updateSummary();
    }

    function updateSummary() {
        const visibleCount = [...document.querySelectorAll('[data-comment-card]')].filter(cardMatches).length;
        // Count mark-hidden separately from filter-hidden so the toolbar
        // attributes each hidden card to its cause: "hidden" means hidden by
        // a mark, never crowded out by the severity/category filters.
        let markedCount = 0;
        let hiddenByMarks = 0;
        Array.from(document.querySelectorAll('[data-comment-card]')).forEach(function(card) {
            if (!card.dataset.mark) {
                return;
            }
            markedCount++;
            if (activeMark === 'all' && hideMarked && matchesFilters(card)) {
                hiddenByMarks++;
            }
        });

        if (emptyState) {
            emptyState.hidden = visibleCount !== 0;
            const emptyText = visibleCount === 0 && hiddenByMarks > 0
                ? ocrT('符合条件的问题已被标记隐藏，可关闭“隐藏已标记”查看。')
                : ocrT('没有符合筛选条件的问题。');
            // Both live regions below announce on textContent changes, so
            // write only when the sentence actually changed — every filter
            // click runs this code and re-announcing the same sentence is
            // noise for screen reader users.
            if (emptyState.textContent !== emptyText) {
                emptyState.textContent = emptyText;
            }
        }

        if (marksCount) {
            const marksText = (document.documentElement.lang === 'en'
                ? `Marked ${markedCount} · Hidden ${hiddenByMarks}`
                : '已标记 ' + markedCount + ' 条 · 已隐藏 ' + hiddenByMarks + ' 条') +
                (marksSaveFailed ? ' · ' + ocrT('浏览器存储不可用，标记尚未保存') : '');
            if (marksCount.textContent !== marksText) {
                marksCount.textContent = marksText;
            }
        }

        const markCounts = { all: 0, fixed: 0, ignored: 0, unmarked: 0 };
        document.querySelectorAll('[data-comment-card]').forEach(function(card) {
            markCounts.all++;
            const state = card.dataset.mark;
            if (state === 'fixed' || state === 'ignored') {
                markCounts[state]++;
            } else {
                markCounts.unmarked++;
            }
        });
        Object.keys(markCounts).forEach(function(state) {
            const count = document.querySelector('[data-mark-filter-count="' + state + '"]');
            if (count) count.textContent = markCounts[state];
        });
    }

    const findingsPager = ocrPager({
        pageSize: 10,
        rows: [...document.querySelectorAll('[data-comment-card]')],
        pager: document.getElementById('findings-pagination'),
        numbers: document.getElementById('findings-page-numbers'),
        filter: cardMatches,
        onRender() {
            groups.forEach(group => {
                const cards = [...group.querySelectorAll('[data-comment-card]')];
                const count = cards.filter(card => !card.hidden).length;
                group.hidden = count === 0;
                group.querySelector('[data-comment-count]').textContent = document.documentElement.lang === 'en' ? `${count} ${count === 1 ? 'finding' : 'findings'}` : count + ' 条问题';
            });
        }
    });
    if (search) search.addEventListener('input', () => { query = search.value.trim().toLowerCase(); updateFilterState(); });

    filters.forEach(function(filter) {
        filter.addEventListener('click', function() {
            const kind = filter.dataset.filterKind;
            const value = filter.dataset.filterValue;
            if (kind === 'severity') {
                activeSeverity = activeSeverity === value ? 'all' : value;
            } else if (kind === 'category') {
                activeCategory = activeCategory === value ? 'all' : value;
            } else if (kind === 'mark') {
                activeMark = activeMark === value ? 'all' : value;
            }
            updateFilterState();
        });
    });

    // Marks are presentation state
    // kept in localStorage, keyed by the session page's path — one session,
    // one browser, no writes anywhere near the session JSONL.
    // An array, not an object literal: property lookups on an object literal
    // reach Object.prototype, so "toString" or "constructor" would pass as a
    // mark state. An array has no such surface.
    const knownMarkStates = ['fixed', 'ignored'];

    // Null-prototype maps: ids come back out of localStorage, and a hostile
    // `__proto__` key must replay as inert data, never reach a prototype.
    function emptyMarks() {
        return Object.create(null);
    }

    function marksStorageKey() {
        return 'ocr-viewer-marks:' + window.location.pathname.replace(/\/$/, '');
    }

    function loadStoredMarks() {
        let raw;
        try {
            raw = localStorage.getItem(marksStorageKey());
        } catch (_) {
            return emptyMarks();
        }
        if (!raw) {
            return emptyMarks();
        }
        let parsed;
        try {
            parsed = JSON.parse(raw);
        } catch (_) {
            return emptyMarks();
        }
        const marks = emptyMarks();
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
            Object.keys(parsed).forEach(function(id) {
                if (knownMarkStates.indexOf(parsed[id]) !== -1) {
                    marks[id] = parsed[id];
                }
            });
        }
        return marks;
    }

    // Set by saveStoredMarks, read by updateFilterState. Every caller
    // persists before triggering the next render, which is what makes the
    // warning appear at the moment a mark silently stops persisting.
    let marksSaveFailed = false;

    function saveStoredMarks(marks) {
        try {
            if (Object.keys(marks).length === 0) {
                // An empty key would accumulate one entry per visited session
                // on a fixed origin with no reclaim path — remove it instead.
                localStorage.removeItem(marksStorageKey());
            } else {
                localStorage.setItem(marksStorageKey(), JSON.stringify(marks));
            }
            marksSaveFailed = false;
        } catch (err) {
            // Storage full or disabled: the in-page marks still work, they
            // just won't survive a reload — say so in the toolbar.
            marksSaveFailed = true;
            console.error('[ocr viewer] could not persist marks:', err);
        }
    }

    let marks = loadStoredMarks();

    function applyMarkState(card, state) {
        const chip = card.querySelector('[data-mark-chip]');
        if (knownMarkStates.indexOf(state) !== -1) {
            card.dataset.mark = state;
            if (chip) {
                chip.textContent = ocrT(state === 'fixed' ? '已修复' : '已忽略');
                chip.className = 'comment-badge mark-chip mark-' + state;
                chip.hidden = false;
            }
        } else {
            delete card.dataset.mark;
            if (chip) {
                // Reset fully so a chip revealed by anything but this function
                // cannot show a stale mark label or color.
                chip.textContent = '';
                chip.className = 'comment-badge mark-chip';
                chip.hidden = true;
            }
        }
    }

    function setMark(markID, state) {
        if (state) {
            marks[markID] = state;
        } else {
            delete marks[markID];
        }
        saveStoredMarks(marks);
    }

    document.querySelectorAll('[data-set-mark]').forEach(function(button) {
        button.addEventListener('click', function() {
            const card = button.closest('[data-comment-card]');
            if (!card || !card.dataset.markId) {
                return;
            }
            setMark(card.dataset.markId, button.dataset.setMark);
            applyMarkState(card, button.dataset.setMark);
            updateFilterState();
        });
    });

    if (hideMarkedToggle) {
        hideMarkedToggle.checked = hideMarked;
        hideMarkedToggle.addEventListener('change', function() {
            hideMarked = hideMarkedToggle.checked;
            storeHideMarked(hideMarked);
            updateFilterState();
        });
    }

    if (clearAllButton) {
        clearAllButton.addEventListener('click', function() {
            marks = emptyMarks();
            saveStoredMarks(marks);
            document.querySelectorAll('[data-comment-card]').forEach(function(card) {
                applyMarkState(card, '');
            });
            updateFilterState();
        });
    }

    // Replay stored marks before the first filter pass so hidden counts and
    // chip states are correct on load.
    document.querySelectorAll('[data-comment-card]').forEach(function(card) {
        if (card.dataset.markId && marks[card.dataset.markId]) {
            applyMarkState(card, marks[card.dataset.markId]);
        }
    });

    document.querySelector('[data-language-switch]')?.addEventListener('change', () => {
        document.querySelectorAll('[data-comment-card]').forEach(card => {
            if (card.dataset.mark) applyMarkState(card, card.dataset.mark);
        });
        updateSummary();
    });
    updateFilterState();
})();
