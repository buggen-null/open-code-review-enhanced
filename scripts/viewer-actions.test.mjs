// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('../internal/viewer/static/actions.js', import.meta.url), 'utf8');
const session = readFileSync(new URL('../internal/viewer/static/session.js', import.meta.url), 'utf8');
const language = readFileSync(new URL('../internal/viewer/static/language.js', import.meta.url), 'utf8');

function chainPage({ original = 'Direct sales', locale = 'zh-CN', translator, exported = false, finding = false } = {}) {
    const field = { hasAttribute: key => finding && key === 'data-finding-original', dataset: {}, textContent: original, firstChild: {data: original} };
    const note = {hidden: true};
    let observe, saved = locale;
    const changes = [], listeners = {};
    const select = {hidden: exported, setAttribute() {}, addEventListener(_, fn) { changes.push(fn); }};
    const report = {
        querySelectorAll: key => !finding && key === '[data-chain-original]' ? [field] : [],
        querySelector: key => key === '[data-chain-language-note]' ? note : null,
    };
    const document = {
        documentElement: {lang: exported ? 'en' : 'zh-CN'}, title: '', addEventListener(type, fn) { listeners[type] = fn; },
        createTreeWalker: () => ({nextNode: () => false}), querySelectorAll: key => finding && key === '[data-finding-original]' ? [field] : [],
        querySelector: key => ({'#call-chains': report, '[data-finding-language-note]': note, '[data-language-switch]': select})[key] || null,
    };
    const context = {document, ocrArrowScroll() {}, NodeFilter: {}, MutationObserver: class { observe() {} },
        localStorage: {getItem: () => saved, setItem: (_, value) => { saved = value; }},
        window: {Translator: translator, IntersectionObserver: class {
            constructor(callback) { observe = callback; }
            observe(node) { assert.equal(node, field); }
        }},
    };
    runInNewContext(language, context);
    runInNewContext(session, context);
    return {field, note, document, t: context.window.ocrT, saved: () => saved,
        exportParams() {
            const formData = new URLSearchParams({format: 'html'});
            listeners.formdata({target: {matches: selector => selector === 'form.export-form'}, formData});
            return formData.toString();
        },
        change(value) { select.value = value; changes.forEach(fn => fn()); },
        visible(isIntersecting) { observe([{target: field, isIntersecting}]); },
    };
}

test('chain summary tracks the viewer locale and standalone reports keep their own language', () => {
    const page = chainPage();
    const summary = '业务调用链 · 已记录链路 266 · 未验证 66';
    assert.equal(page.t(summary), summary);
    page.change('en');
    assert.equal(page.document.documentElement.lang, 'en');
    assert.equal(page.exportParams(), 'format=html&lang=en');
    assert.equal(page.t(summary), 'Business call chains · Recorded flows 266 · Unverified 66');
    assert.equal(page.t('（123 条）'), '(123)');
    assert.equal(page.t('10 条'), '10');
    assert.equal(page.t('补查关键词 · 下一步'), 'Follow-up search · Next step');
    page.change('zh-CN');
    assert.equal(page.t(summary), summary);
    assert.equal(page.t('（123 条）'), '（123 条）');
    assert.equal(page.t('10 条'), '10 条');
    assert.equal(page.exportParams(), 'format=html&lang=zh-CN');
    const exported = chainPage({exported: true});
    assert.equal(exported.t('业务调用链'), 'Business call chains');
    assert.equal(exported.saved(), 'zh-CN');
});

test('mixed legacy findings translate prose separately from headings and code', async () => {
    const calls = [];
    const page = chainPage({finding: true,
        original: '标题： Refund blocked\n接口信息： POST /refund\n问题描述： Missing gift\n修复后代码： map.put(a, b);\n需确认事项： None',
        translator: {availability: async () => 'available', create: async () => ({translate: async text => {
            calls.push(text);
            return {'Refund blocked': '退款被阻止', 'Missing gift': '缺少赠品'}[text];
        }})},
    });
    page.visible(true);
    await new Promise(setImmediate);
    assert.deepEqual(calls, ['Refund blocked', 'Missing gift']);
    assert.equal(page.field.firstChild.data, '标题：退款被阻止\n接口信息：POST /refund\n问题描述：缺少赠品\n修复后代码：map.put(a, b);\n需确认事项：无');
    page.change('en');
    await new Promise(setImmediate);
    assert.equal(page.field.firstChild.data, 'Title: Refund blocked\nAPI: POST /refund\nDescription: Missing gift\nFixed code: map.put(a, b);\nPending confirmation: None');
    assert.equal(page.t('文件审核 已完成 · 链路待验证 46'), 'File review Completed · Flows pending verification 46');
    page.change('zh-CN');
    await new Promise(setImmediate);
    assert.equal(calls.length, 2);
    assert.match(page.field.firstChild.data, /缺少赠品/);
});

test('legacy multiline findings keep code intact and reset off-screen prose', async () => {
    const original = '问题描述：\nMissing validation\n```go\nvalidate()\n```\n修复后代码：\nrun()\n验证方式：\nRun tests';
    const calls = [];
    const page = chainPage({finding: true, original, translator: {
        availability: async () => 'available', create: async () => ({translate: async text => {
            calls.push(text);
            return '译文';
        }}),
    }});
    page.visible(true);
    await new Promise(setImmediate);
    assert.deepEqual(calls, ['Missing validation', 'Run tests']);
    assert.equal(page.field.firstChild.data, original.replace('Missing validation', '译文').replace('Run tests', '译文'));
    page.visible(false);
    page.change('en');
    assert.equal(page.field.firstChild.data, original);
});

test('legacy flows translate locally on demand and ignore a late response after switching back', async () => {
    let calls = 0, resolve;
    const page = chainPage({translator: {
        async availability({sourceLanguage, targetLanguage}) {
            assert.equal(sourceLanguage, 'en');
            assert.equal(targetLanguage, 'zh');
            return 'available';
        },
        async create() { return {translate() { calls++; return new Promise(done => { resolve = done; }); }}; },
    }});
    page.visible(false);
    assert.equal(calls, 0);
    page.visible(true);
    await new Promise(setImmediate);
    assert.equal(calls, 1);
    page.change('en');
    resolve('直销');
    await new Promise(setImmediate);
    assert.equal(page.field.firstChild.data, 'Direct sales');
    page.change('zh-CN');
    await new Promise(setImmediate);
    assert.equal(page.field.firstChild.data, '直销');
    assert.equal(calls, 1);
    page.change('en');
    assert.equal(page.field.firstChild.data, 'Direct sales');
});

test('legacy text survives missing language packs and failed translations', async () => {
    for (const translator of [undefined, {availability: async () => 'downloadable'}, {
        availability: async () => 'available', create: async () => ({translate: async () => { throw Error('offline'); }}),
    }]) {
        const page = chainPage({original: '直销', locale: 'en', translator});
        page.visible(true);
        await new Promise(setImmediate);
        assert.equal(page.note.hidden, false);
        assert.equal(page.field.firstChild.data, '直销');
    }
});

test('repository filtering matches joint display text and the original path', () => {
    const repos = readFileSync(new URL('../internal/viewer/static/repos.js', import.meta.url), 'utf8');
    let filter, search, resets = 0;
    const input = { addEventListener: (_, fn) => { search = fn; } };
    runInNewContext(repos, {
        document: { getElementById: () => input, querySelector: () => ({}) },
        ocrArrowScroll() {},
        ocrPager(options) { filter = options.filter; return { reset() { resets++; } }; },
    });
    const joint = { querySelector: () => ({textContent: 'Joint review · web · billing', dataset: {repositoryName: 'joint-2-projects-63d015a52a59'}}) };
    const single = { querySelector: () => ({textContent: 'opt-server', dataset: {}}) };
    for (const [value, a, b] of [[' BILLING ', true, false], ['63D015A52A59', true, false], ['server', false, true], ['', true, true]]) {
        input.value = value;
        search();
        assert.equal(filter(joint), a);
        assert.equal(filter(single), b);
    }
    assert.equal(resets, 4);
});

test('delete action uses an accessible confirmation dialog', () => {
    assert.match(source, /createElement\('dialog'\)/);
    assert.match(source, /dialog\.className = 'action-dialog'/);
    assert.match(source, /确认删除/);
    assert.match(source, /event\.key === 'Escape'/);
    assert.match(source, /X-OCR-Confirm/);
    assert.match(source, /method: 'DELETE'/);
});

test('delete action reports failures without navigating', () => {
    assert.match(source, /无法连接服务/);
    assert.match(source, /删除失败，请稍后重试/);
    assert.match(source, /button\.dataset\.returnUrl/);
});

test('path copy exposes the complete path and a manual fallback', () => {
    assert.match(source, /复制完整路径/);
    assert.match(source, /copy-path-input/);
    assert.match(source, /navigator\.clipboard/);
});

test('session ID links are not intercepted by copy actions', () => {
    assert.match(source, /querySelectorAll\('\[data-copy-path\]'\)/);
    assert.match(source, /querySelectorAll\('\.session-id\[title\], \.session-id-value\[data-session-id\]'\)/);
    assert.match(source, /session-copy-popup/);
    assert.match(source, /copyValue\(activeID\.dataset\.sessionId \|\| activeID\.title, '会话 ID'/);
    assert.doesNotMatch(source, /sessionIDs\.forEach\(el => el\.addEventListener\('click'/);
});
