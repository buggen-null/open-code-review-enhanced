// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

(() => {
    const form = document.querySelector('.submission-form');
    if (!form || typeof window.fetch !== 'function') return;
    const pageURL = new URL(window.location.href);
    const submitURL = new URL(form.getAttribute('action') || pageURL.pathname, pageURL);
    const pageDirectory = pageURL.pathname.endsWith('/') ? pageURL.pathname : pageURL.pathname.replace(/[^/]*$/, '');
    const tasksURL = new URL('tasks', new URL(pageDirectory, pageURL)).toString();
    const modal = document.querySelector('[data-submission-error]');
    const message = modal && modal.querySelector('[data-submission-error-message]');
    const closeModal = () => { if (modal) modal.hidden = true; };
    const showError = text => {
        if (!modal || !message) return window.alert(text);
        message.textContent = text;
        modal.hidden = false;
        const button = modal.querySelector('[data-submission-error-close]');
        if (button) button.focus();
    };
    modal?.querySelectorAll('[data-submission-error-close]').forEach(element => element.addEventListener('click', closeModal));

    const choices = Array.from(form.querySelectorAll('.project-choice'));
    const search = form.querySelector('[data-project-search]');
    const urls = form.elements.git_url;
    const counter = form.querySelector('[data-project-count]');
    const projectCount = () => form.querySelectorAll('[name="project"]:checked').length +
        urls.value.split(/\r?\n/).filter(line => line.trim()).length;
    const refreshSelection = () => {
        const count = projectCount();
        const joint = count > 1;
        const label = document.documentElement.lang === 'en'
            ? `${count} selected` : `已选 ${count} 个项目`;
        if (counter.textContent !== label) counter.textContent = label;
        form.querySelector('[data-joint-hint]').hidden = !joint;
        form.querySelector('[data-resume-field]').hidden = joint;
        form.elements.resume_session_id.disabled = joint;
        form.elements.submitted_by.required = !joint;
    };
    search?.addEventListener('keydown', event => {
        if (event.key === 'Enter' && !event.isComposing) event.preventDefault();
    });
    search?.addEventListener('input', () => {
        const query = search.value.trim().toLowerCase();
        for (const choice of choices) choice.hidden = !choice.textContent.toLowerCase().includes(query);
        form.querySelector('[data-no-projects]').hidden = choices.some(choice => !choice.hidden);
    });
    form.addEventListener('change', refreshSelection);
    urls.addEventListener('input', refreshSelection);
    document.querySelector('[data-language-switch]')?.addEventListener('change', refreshSelection);
    refreshSelection();
    const available = new Set(choices.map(choice => choice.querySelector('input').value));
    if (pageURL.searchParams.getAll('project').some(key => !available.has(key))) {
        showError('部分项目已不在列表中，请核对选择并补充缺失的仓库后再提交。');
    }

    form.addEventListener('submit', async event => {
        event.preventDefault();
        const button = form.querySelector('button[type="submit"]');
        if (button) button.disabled = true;
        try {
            const data = new FormData(form);
            const count = projectCount();
            if (!count) throw new Error('请选择项目或填写 Git 仓库地址。');
            const required = [['target_branch', '请填写审核分支。'], ['base_branch', '请填写对比分支。']];
            if (count === 1) required.push(['submitted_by', '请填写提交人。']);
            for (const [name, text] of required) {
                if (!String(data.get(name) || '').trim()) throw new Error(text);
            }
            const encoded = new URLSearchParams();
            for (const [name, value] of data.entries()) {
                encoded.append(name, String(value));
            }
            const response = await fetch(submitURL, {
                method: 'POST',
                headers: { 'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8' },
                body: encoded.toString(),
                credentials: 'same-origin',
                redirect: 'follow'
            });
            if (!response.ok) {
                const message = (await response.text()).trim() || '提交审核失败，请检查表单内容后重试。';
                throw new Error(message);
            }
            window.location.assign(tasksURL);
        } catch (error) {
            showError(error instanceof Error ? error.message : '提交审核失败，请稍后重试。');
            if (button) button.disabled = false;
        }
    });
})();
