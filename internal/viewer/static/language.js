// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// The viewer renders data on the server and also creates controls in several
// browser scripts.  Keep one locale registry at the document boundary so both
// paths use the same source keys instead of maintaining page-specific switchers.
(() => {
    const selector = '[data-language-switch]';
    const select = document.querySelector(selector);

    const messages = {
        '留空使用默认目录': 'Leave blank for the default directory',
        '使用中': 'In use', '配置来源': 'Source', 'API Key 已配置': 'API key configured', '认证由服务器管理': 'Server-managed authentication',
        '沿用服务器配置，无需重新填写。保存其他设置不会复制或更改服务器密钥。': 'The server settings are inherited. Saving other settings leaves the server key in place without copying it.',
        '请检查账号、密钥和模型名称，不能包含换行或非法字符。': 'Check the username, key and model for invalid characters or line breaks.',
        '请填写完整的中转站 HTTP(S) 地址、协议、模型和 API Key。': 'Enter an HTTP(S) gateway URL, protocol, model and API key.',
        '请检查 Git HTTP(S) 地址，使用认证时必须同时提供地址、账号和密码。': 'Check the Git URL. Authentication requires an HTTP(S) URL, username and password.',
        '请输入服务器上有效的绝对目录路径。': 'Enter a valid absolute directory path on the server.',
        '请检查公共仓库地址，每行填写一个仓库。': 'Check the shared repositories. Enter one URL per line.',
        '更换中转站地址、Git 地址或账号时，请重新输入对应密钥或密码，或勾选清除。': 'Re-enter or remove the saved credentials when changing the endpoint or username.',
        '审核仓库': 'Repositories', '审核任务': 'Review tasks', '全部任务': 'All tasks', '成功': 'Success', '排队中': 'Queued',
        '默认提示词': 'Default prompt', '审核任务列表': 'Review task list',
        '设置': 'Settings', '公共设置': 'Shared settings', '返回提交审核': 'Back to submission',
        '单项目和联合评审共用。运行中的任务保持原配置，已入队任务的代码目录不变。': 'Applies to single and joint reviews. Running tasks keep their configuration. Queued tasks keep their checkout directories.',
        '已保存公共设置': 'Shared settings saved', '审核模型': 'Review models',
        '配置别名': 'Profile name', '可选，用于区分同名模型': 'Optional label for models with the same name',
        '服务器默认模型': 'Server default', '默认审核模型': 'Default review model', '本次审核模型': 'Model for this review', '默认': 'Default',
        '切换只对本次审核生效，不会修改公共设置。': 'This choice applies only to this review.',
        '添加模型': 'Add model', '将新增模型设为默认模型': 'Set the new model as the default',
        '请重新选择模型': 'Choose a model again', '删除此模型配置和密钥': 'Delete this profile and its key',
        '提交审核时可单独切换模型。展开已保存的配置可修改 API Key。': 'Select a model when submitting a review. Expand a saved profile to change its API key.',
        '留空沿用服务器的模型配置。首次添加的模型会设为默认模型。': 'Leave blank to use server settings. The first model you add becomes the default.',
        '模型配置重复，请填写不同的配置别名。': 'Duplicate profile. Use a different profile name.',
        '模型配置已变更或删除，请刷新页面并重新选择模型。': 'The model profile changed or was removed. Reload and select a model again.',
        '修改管理口令': 'Change admin token', '更新管理口令': 'Update admin token', '当前管理口令': 'Current admin token',
        '新管理口令': 'New admin token', '确认新口令': 'Confirm new token', '至少 16 个字符': 'At least 16 characters',
        '管理口令已更新，旧口令已失效。': 'Admin token updated. The previous token is no longer valid.',
        '此操作只修改管理口令，请先保存上方的其他设置。': 'Save any other settings above before updating the admin token separately.',
        '新口令至少需要 16 个字符，不能与原口令相同或包含首尾空格。请确认两次输入一致。': 'Enter a different token of at least 16 characters twice. Avoid leading or trailing spaces.',
        '管理口令由环境变量控制，请在服务器上修改 OCR_VIEWER_ADMIN_TOKEN 并重启服务。': 'Change OCR_VIEWER_ADMIN_TOKEN on the server and restart the viewer.',
        'API 地址': 'API URL', 'API 协议': 'API protocol', '模型名称': 'Model name', '中转站提供的模型 ID': 'Model ID from the gateway',
        '已配置，留空保留': 'Configured. Leave blank to keep.', '尚未配置': 'Not configured',
        'Git 仓库与代码目录': 'Git repositories and checkouts',
        '服务器已能拉取仓库时，账号和密码可留空。网页凭据仅用于同协议、同主机和指定路径下的 HTTP(S) 仓库。SSH 沿用服务器配置。': 'If the server can already fetch repositories, leave the username and password blank. Viewer credentials apply only to HTTP(S) repositories under the configured scheme, host and path. SSH uses the server configuration.',
        '留空沿用服务器 Git 配置': 'Leave blank to use server Git settings',
        '提交审核时可直接选择的项目': 'Projects available for review',
        '包括公共仓库、历史任务和本地检出项目，无需重复添加。': 'Shared repositories, past submissions and local checkouts are already available.',
        'Git 基础地址': 'Git base URL', '公共代码目录': 'Default checkout directory', 'Git 账号': 'Git username', 'Git 密码或访问令牌': 'Git password or access token',
        '公共仓库地址（每行一个）': 'Shared repositories (one per line)',
        '支持完整地址或相对 Git 基础地址的路径。保存后可在提交审核时勾选。请勿将密码写入地址。': 'Enter full URLs or paths relative to the Git base URL. Saved repositories appear in the project picker. Keep passwords out of URLs.',
        '清除 Git 账号和密码': 'Remove Git credentials', '保存设置': 'Save settings', '保存公共设置': 'Save shared settings',
        '管理口令': 'Admin token', '请从服务器的数据目录读取管理口令。默认路径为': 'Read the admin token from the server data directory. Default path',
        '使用服务器环境变量 OCR_VIEWER_ADMIN_TOKEN 中的口令。': 'Use the token from OCR_VIEWER_ADMIN_TOKEN on the server.',
        '密钥和密码保存到服务器的私有配置文件，页面不会回显。更换地址或账号时需重新填写对应凭据。请通过 HTTPS 或本机连接操作。': 'Secrets are stored in a private server file and never displayed. Enter new credentials when changing the endpoint or account. Use HTTPS or localhost.',
        '留空使用公共代码目录。多个仓库会分别使用项目子目录。': 'Leave blank for the shared root. Each repository uses its own subdirectory.',
        '联合评审分别显示文件审核和链路核查状态。所有项目都需要有这两个远程分支。': 'Joint reviews show file review and call chain status separately. Both remote branches must exist in all repositories.',
        '文件审核': 'File review', '链路待验证': 'Flows pending verification', '链路已核查': 'Flows checked', '链路核查不完整': 'Incomplete trace coverage',
        '个文件已完成复查': 'files re-reviewed', '两次审核方式不同（': 'Review modes differ (', '），对比结果可能覆盖了不同的文件范围。': '). File coverage may differ.',
        '审核后会话没有覆盖记录，疑似已修复的问题需要人工确认。': 'The later session has no coverage record. Confirm apparent fixes manually.',
        '审核后会话未完整结束，请确认覆盖范围后再接受修复结果。': 'The later session is incomplete. Check coverage before accepting fixes.',
        '审核前会话时间晚于审核后会话，请检查选择是否正确。': 'The earlier session has a later timestamp. Check your selection.',
        '已记录的问题仍可查看。待验证链路的跨项目行为尚未确认，请按补查建议核实。': 'Recorded findings remain available. Cross-project behavior is uncertain for unverified flows. Follow the suggested checks.',
        '审核后的会话仍有待验证链路，请结合调用链报告确认跨项目修复。': 'Some flows remain unverified in the later session. Check the call chain report before accepting cross-project fixes.',
        '审核不完整': 'Incomplete', '任务说明': 'Task details', '业务调用链': 'Business call chains', '已记录链路': 'Recorded flows',
        '未验证': 'Unverified', '已核查': 'Verified', '发现问题': 'Issue found', '项目内': 'Local only', '修改前': 'Before change',
        '调用标识': 'Contract identifier', '缺少证据的项目': 'Projects missing evidence', '缺少证据的文件': 'Files missing evidence', '排除文件': 'Excluded files',
        '缺少跨项目调用证据，无法确认上下游是否一致。': 'Cross-project evidence is missing. Caller and callee compatibility is unverified.',
        '接口契约': 'Contracts', '字段传递': 'Data flow', '状态流转': 'State transitions', '数据读写': 'Persistence', '事务与异常': 'Transactions and failures', '重试与幂等': 'Retries and idempotency', '消息与消费': 'Events', '兼容性': 'Compatibility',
        '基于选中仓库的静态代码核查，未执行真实接口联调。排除文件不计入覆盖范围。': 'Static analysis of selected repositories. No live integration tests ran. Excluded files are outside the coverage count.',
        '查看调用链报告': 'View call chain report', '未验证链路': 'Unverified flows', '审核失败文件': 'Failed files', '跳过文件': 'Skipped files',
        '源码证据不足': 'Missing source evidence', '缺少外部实现': 'External implementation missing', '需运行验证': 'Runtime verification needed',
        '未分类': 'Unclassified', '补查关键词': 'Follow-up search', '下一步': 'Next step',
        '待确认：': 'Pending confirmation:', '代码段最后修改人：': 'Last modified by:', '需确认事项：': 'Pending confirmation:',
        '部分问题仅保存了单语内容。浏览器本地翻译不可用时显示原文，重新提交审核可生成双语报告。': 'Some findings were saved in one language. If on-device translation is unavailable, the original text is shown. Resubmit the review for a bilingual report.',
        '部分链路仅保存了单语内容。浏览器本地翻译不可用时显示原文，重新提交审核可生成双语报告。': 'Some flows were saved in one language. If on-device translation is unavailable, the original text is shown. Resubmit the review for a bilingual report.',
        '个项目': 'projects',
        '文件审核未完成': 'File review incomplete', '调用链记录格式异常': 'Invalid call chain record',
        '无法读取调用链报告，请检查会话记录。': 'Call chain report unavailable. Check the session log.',
        '缺少审核结果清单，请检查会话是否正常结束。': 'Review manifest missing. Check how the session ended.',
        '没有入选的改动文件，请检查分支和排除规则。': 'No changes selected. Check branches and exclusion rules.',
        '调用链证据或文件覆盖不完整，请查看会话中的业务调用链报告。': 'Evidence or file coverage is incomplete. See the call chain report in the session.',
        '提交审核': 'Submit review', '返回任务': 'Back to tasks', '审核范围': 'Review scope', '对比分支': 'Base branch',
        '填写一组分支，选择一个或多个项目。多个项目将合并到同一次评审中。': 'Enter a branch pair and select projects to review together in one session.',
        '涉及项目': 'Projects', '搜索项目': 'Search projects', '搜索项目名称或 Git 地址': 'Search by project name or Git URL',
        '请选择项目或填写 Git 仓库地址。': 'Select a project or enter a Git repository URL.',
        '可选：补充本次审核的重点、业务背景或特殊要求': 'Optional review priorities, business context or special requirements',
        '部分项目已不在列表中，请核对选择并补充缺失的仓库后再提交。': 'Some projects are no longer listed. Check your selection and add missing repositories before resubmitting.',
        '没有匹配的项目，可在下方添加仓库。': 'No matching projects. Add a repository below.',
        '添加 Git 仓库': 'Add Git repositories', 'Git 仓库地址（每行一个）': 'Git URLs (one per line)', '代码存放目录': 'Checkout directory',
        '仅用于新填的仓库。多个仓库会分别使用项目子目录。': 'Applies to new URLs only. Multiple repositories use separate project subdirectories.',
        '联合评审会核对前后端接口和服务间调用，在同一会话中按项目路径展示问题。所有项目都需要有这两个远程分支。': 'Joint review checks frontend and backend contracts and service calls. Findings show project paths in one session. Both remote branches must exist in every project.',
        '联合评审': 'Joint review', '审核选项': 'Review options', '提交人': 'Submitted by', '联合评审可选': 'Optional for joint reviews', '恢复会话 ID': 'Resume session ID',
        '可选': 'Optional', '扩展提示词': 'Additional instructions', '提交到审核队列': 'Queue review', '重新提交': 'Resubmit',
        '使用远程分支的最新提交，不包含本地未推送的改动。不会切换已有项目的分支。': 'Reviews the latest remote commits. Local unpushed changes are excluded. Existing checkouts stay on their current branch.',
        '标记状态': 'Mark status', '按标记状态筛选': 'Filter by mark state', '未标记': 'Unmarked',
        '代码审核工作台': 'Code Review Workbench', '审核工作台': 'Review Workspace', '代码仓库': 'Repositories', '审核会话': 'Review Sessions', '审核会话详情': 'Review session details', '审核分析': 'Review analysis',
        '查看审核结果，或选择两个会话进行问题变化对比。': 'Review results or compare changes between two sessions.', '选择仓库查看审核会话、问题明细和历史对比。': 'Choose a repository to view sessions, findings and history.',
        '返回仓库': 'Back to repositories', '返回会话': 'Back to sessions', '查看会话': 'View sessions', '搜索仓库': 'Search repositories', '搜索仓库名称': 'Search repository names', '搜索会话': 'Search sessions', '搜索会话、分支或模型': 'Search sessions, branches, or models', '搜索问题': 'Search findings', '文件路径或问题描述': 'File path or finding description',
        '对比两个会话': 'Compare two sessions', '建议选择较早的会话作为“审核前”，较新的会话作为“审核后”。': 'Choose the older session as “Before review” and the newer one as “After review”.', '审核前': 'Before review', '审核后': 'After review', '开始对比': 'Compare', '对比': 'Compare', '会话对比': 'Session comparison', '对比两次审核的问题变化，确认哪些问题已消失、仍然存在，或尚未复查。': 'Compare findings between reviews to see what was fixed, remains, or was not reviewed.',
        '导出': 'Export', '导出 HTML': 'Export HTML', '导出 Markdown': 'Export Markdown', '选择导出格式': 'Select export format', '删除': 'Delete', '删除会话': 'Delete session', '操作': 'Actions', '状态': 'Status', '需要注意': 'Notice', '筛选结果': 'Filter results', '问题多时可按状态筛选': 'Filter by status when there are many findings',
        '仓库': 'Repository', '会话': 'Session', '审核分支': 'Review branch', '分支': 'Branch', '起点分支': 'Base branch', '目标分支': 'Target branch', '审核类型': 'Review type', '审核方式': 'Review mode', '方式': 'Mode', '起点': 'Base', '终点': 'Target', '提交': 'Commit', '目录': 'Directory', '模型': 'Model', '文件': 'Files', '问题': 'Findings', '审核问题': 'Review findings', '耗时': 'Duration', '开始时间': 'Started', '最近修改': 'Last modified', '会话数': 'Sessions', '进度': 'Progress', '数据按最近修改时间排序': 'Sorted by last modified time',
        '提交对比': 'Commit comparison', '范围对比': 'Range comparison', '工作区': 'Working tree', '暂存区': 'Staging area', '分支类型': 'Branch review', 'Merge 类型': 'Merge review', '未设置': 'Not set', '未知': 'Unknown',
        '新增问题': 'New findings', '未修复问题': 'Unresolved findings', '仍未修复': 'Still unresolved', '疑似已修复': 'Apparently resolved', '尚未复查': 'Not reviewed', '全部': 'All', '新增': 'New', '未修复': 'Unresolved', '待处理': 'Action needed', '待确认': 'Needs confirmation', '处理建议': 'Recommendation', '优先修复': 'Fix first', '建议修复': 'Recommended fix', '评估后排期': 'Review and schedule', '现有代码': 'Existing code', '建议修改': 'Suggested change', '审核后新发现的问题，建议纳入当前修复计划。': 'Findings first seen after the review; add them to the current fix plan.', '两次审核都发现的问题，优先处理高风险项。': 'Findings present in both reviews; prioritize high-risk items.', '审核后未再发现的问题，仍建议结合测试和变更内容确认。': 'Findings no longer detected; confirm with tests and the changes.', '审核后没有成功复查的问题，不能直接视为已修复。': 'Findings that were not successfully reviewed cannot be considered fixed.', '当前分类没有问题。': 'No findings in this category.',
        '结果概览': 'Results overview', '按问题状态查看本次对比结果。': 'View comparison results by finding status.', '仅在审核后出现': 'Present only after the review', '两次审核均存在': 'Present in both reviews', '已复查文件中消失': 'No longer found in reviewed files', '无法判断修复状态': 'Fix status cannot be determined',
        '审核覆盖': 'Review coverage', '选中文件': 'Selected files', '已完成': 'Completed', '复用': 'Reused', '复用结果': 'Reused results', '未变更文件 · 复用结果': 'Unchanged file · reused result', '失败': 'Failed', '跳过': 'Skipped', '请求失败': 'Request failures', 'Token 用量': 'Token usage', '输入 Token': 'Input tokens', '输出 Token': 'Output tokens', 'Token 总量': 'Total tokens', '模型请求': 'Model requests', '缓存读取': 'Cache reads', '缓存写入': 'Cache writes', '按文件统计': 'By file', '文件用量统计': 'File token usage', '合计': 'Total',
        '严重程度': 'Severity', '按严重程度筛选': 'Filter by severity', '严重': 'Critical', '高': 'High', '中': 'Medium', '低': 'Low', '未标注': 'Unspecified', '问题类型': 'Finding type', '按类型筛选': 'Filter by type', 'BUG': 'BUG', '安全': 'Security', '性能': 'Performance', '可维护性': 'Maintainability', '测试': 'Tests', '代码风格': 'Code style', '文档': 'Documentation', '其他': 'Other', '隐藏已标记': 'Hide marked', '清除全部标记': 'Clear all marks', '已修复': 'Fixed', '已忽略': 'Ignored', '清除标记': 'Clear mark', '问题唯一 ID': 'Unique finding ID',
        '审核文件': 'Reviewed files', '会话任务': 'Session tasks', '审核过程': 'Review process', '审核规划': 'Review planning', '代码审核': 'Code review', '文件分组': 'File grouping', '上下文整理': 'Context consolidation', '问题定位': 'Finding location', '请求': 'Request', '错误': 'Error', '错误详情': 'Error details', '推理过程': 'Reasoning', '模型原始响应': 'Raw model response', '工具调用': 'Tool calls', '查看详情': 'View details', '参数': 'Arguments', '结果': 'Result',
        '审核中': 'In review', '已中止': 'Aborted', '旧版会话': 'Legacy session', '部分完成': 'Partially complete', '已跳过': 'Skipped',
        '删除这条会话？': 'Delete this session?', '删除这个仓库？': 'Delete this repository?', '取消': 'Cancel', '关闭': 'Close', '确认删除': 'Confirm delete', '正在删除…': 'Deleting…', '重试删除': 'Retry deletion', '删除后无法恢复。仅删除审核记录，不影响项目源码。': 'This cannot be undone. Only review records are removed; source files are not affected.', '将删除该仓库的全部审核会话记录，不会影响项目源码。': 'All review sessions for this repository will be deleted. Source files are not affected.', '无法连接服务，请检查连接后重试。': 'Unable to connect. Check the connection and try again.', '请求未通过验证，请刷新页面后重试。': 'Request was rejected. Refresh the page and try again.', '删除失败，请稍后重试。': 'Deletion failed. Try again later.', '删除仓库失败，请稍后重试。': 'Repository deletion failed. Try again later.', '复制': 'Copy', '复制完整路径': 'Copy full path', '完整路径已复制': 'Full path copied', '完整路径': 'Full path', '复制路径': 'Copy path', '浏览器暂时无法写入剪贴板，请选中后手动复制。': 'The browser cannot write to the clipboard. Select and copy the path manually.',
        '还没有审核数据': 'No review data yet', '完成一次代码审核后，会话会自动出现在这里。': 'Sessions appear here after a review is completed.', '暂无会话': 'No sessions', '这个仓库还没有可展示的审核会话。': 'This repository has no review sessions yet.', '没有符合条件的会话，请尝试其他关键词。': 'No matching sessions. Try another search.', '没有符合筛选条件的问题。': 'No findings match the selected filters.', '符合条件的问题已被标记隐藏，可关闭“隐藏已标记”查看。': 'Matching findings are hidden by marks. Turn off “Hide marked” to view them.', '浏览器存储不可用，标记尚未保存': 'Browser storage is unavailable; marks have not been saved.',
        '选择语言': 'Select language', '中文': 'Chinese', '每页': 'Per page', '每页条数': 'Items per page', '上一页': 'Previous page', '下一页': 'Next page', '仓库列表': 'Repository list', '审核会话列表': 'Review session list', '仓库分页': 'Repository pagination', '会话分页': 'Session pagination', '问题分页': 'Finding pagination', '请选择两个不同的会话': 'Select two different sessions',
        '个文件': 'files', '条问题': 'findings', '项任务': 'tasks', '次请求': 'requests', '第': 'Page ', '页': '', '行': 'line', '共': 'Total'
    };
    const sortedKeys = Object.keys(messages).sort((a, b) => b.length - a.length);
    const sourceText = new WeakMap();
    const sourceAttributes = new WeakMap();
    const sourceTitle = document.title;
    const excluded = 'script, style, pre, code, .response-text, .finding-content, .comment-content, [data-i18n-skip]';
    const language = () => select?.hidden ? document.documentElement.lang : localStorage.getItem('ocr-viewer-language') || 'zh-CN';
    const translate = (value, locale = language()) => {
        if (locale !== 'en' || !value || !value.trim()) return value;
        if (Object.prototype.hasOwnProperty.call(messages, value)) return messages[value];
        const normalized = value.replace(/^（(\d+) 条）$/, '($1)').replace(/^(\d+) 条$/, '$1')
            .replace(/^第 (\d+) 行(?: - (\d+) 行)?$/, (_, from, to) => to ? `Lines ${from}–${to}` : `Line ${from}`);
        return sortedKeys.reduce((text, key) => text.split(key).join(messages[key]), normalized);
    };
    window.ocrT = translate;
    window.ocrFormatCount = (count, noun = 'items') => language() === 'en' ? `${count} ${noun}` : `${count} 条`;
    window.ocrFormatPage = (current, total, count) => language() === 'en' ? `${count} ${count === 1 ? 'item' : 'items'} · Page ${current} of ${total}` : `${count} 条记录 · 第 ${current}/${total} 页`;
    if (!select) return;
    const translatableNode = node => node.parentElement && !node.parentElement.closest(excluded + ', textarea');
    function render(locale) {
        document.documentElement.lang = locale;
        document.title = translate(sourceTitle, locale);
        const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
        while (walker.nextNode()) {
            const node = walker.currentNode;
            if (!translatableNode(node)) continue;
            if (!sourceText.has(node)) sourceText.set(node, node.nodeValue);
            node.nodeValue = translate(sourceText.get(node), locale);
        }
        document.querySelectorAll('[title], [placeholder], [aria-label]').forEach(element => {
            if (element.closest(excluded)) return;
            const attrs = ['title', 'placeholder', 'aria-label'];
            if (!sourceAttributes.has(element)) sourceAttributes.set(element, new Map());
            const original = sourceAttributes.get(element);
            attrs.forEach(name => {
                if (!element.hasAttribute(name)) return;
                if (!original.has(name)) original.set(name, element.getAttribute(name));
                element.setAttribute(name, translate(original.get(name), locale));
            });
        });
        select.value = locale;
        select.setAttribute('aria-label', locale === 'en' ? 'Select language' : '选择语言');
        if (!select.hidden) localStorage.setItem('ocr-viewer-language', locale);
    }
    select.addEventListener('change', () => render(select.value));
    document.addEventListener('formdata', event => {
        if (event.target.matches('form.export-form')) event.formData.set('lang', document.documentElement.lang);
    });
    render(language());
    let queued = false;
    new MutationObserver(() => {
        if (queued) return;
        queued = true;
        queueMicrotask(() => { queued = false; render(language()); });
    }).observe(document.body, { childList: true, subtree: true });
})();
