<template>
  <div class="c-page">

  <a class="skip" href="#main">{{ tr('跳到主要内容', 'Skip to main content') }}</a>
  <div class="aurora" aria-hidden="true"></div>
  <svg width="0" height="0" style="position:absolute;overflow:hidden" aria-hidden="true">
    <symbol id="i-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></symbol>
    <symbol id="i-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></symbol>
    <symbol id="i-layers" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="m3 12 9 5 9-5M3 16l9 5 9-5"/></symbol>
    <symbol id="i-route" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><circle cx="6" cy="18" r="2.5"/><circle cx="18" cy="6" r="2.5"/><path d="M8.5 18H14a4 4 0 0 0 0-8h-4a4 4 0 0 1 0-8h5.5"/></symbol>
    <symbol id="i-chart" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M4 19V5M4 19h16M7 15l4-5 3 3 5-7"/></symbol>
    <symbol id="i-shield" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 4.5 6v5.5c0 4.6 3.2 8 7.5 9.5 4.3-1.5 7.5-4.9 7.5-9.5V6L12 3Z"/><path d="m9 12 2 2 4-4"/></symbol>
    <symbol id="i-key" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><circle cx="8" cy="15" r="4"/><path d="m11 12 9-9M16 7l3 3M18 5l2 2"/></symbol>
    <symbol id="i-gauge" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M4 18a8 8 0 1 1 16 0M12 14l4-4"/><circle cx="12" cy="14" r="1.3"/></symbol>
    <symbol id="i-code" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="m8 8-4 4 4 4M16 8l4 4-4 4M14 5l-4 14"/></symbol>
  </svg>

  <header class="site-header">
    <nav class="nav-shell" :aria-label="tr('主导航', 'Main navigation')">
      <a class="brand" href="/" :aria-label="tr('元欣AI 首页', 'Yuanxin AI home')"><span class="brand-mark"><img v-if="siteLogo" :src="siteLogo" alt="" style="width:100%;height:100%;object-fit:contain" /><svg v-else viewBox="0 0 24 24" fill="currentColor"><path d="M12 3.5 13.9 10l6.6 2-6.6 1.9L12 20.5l-1.9-6.6L3.5 12l6.6-2L12 3.5Z"/></svg></span><span class="brand-copy"><strong>{{ siteName }}</strong><small>AI Gateway</small></span></a>
      <div class="nav-links"><a href="#capabilities">{{ tr('核心能力', 'Capabilities') }}</a><a href="#models">{{ tr('模型生态', 'Model ecosystem') }}</a><a href="#quickstart">{{ tr('接入文档', 'Docs') }}</a><router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ tr('模型广场', 'Model Plaza') }}</router-link></div>
      <div class="nav-actions"><div class="c-locale"><LocaleSwitcher /></div><a class="nav-login" :href="isAuthenticated ? dashboardPath : '/login'">{{ isAuthenticated ? tr('控制台', 'Console') : tr('登录', 'Log in') }}</a><a class="btn btn-primary btn-sm" :href="primaryPath">{{ tr('开始使用', 'Get started') }}<svg class="icon" aria-hidden="true"><use href="#i-arrow"/></svg></a></div>
    </nav>
    <nav class="mobile-links" :aria-label="tr('移动端导航', 'Mobile navigation')"><a href="#capabilities">{{ tr('核心能力', 'Capabilities') }}</a><a href="#models">{{ tr('模型生态', 'Model ecosystem') }}</a><a href="#quickstart">{{ tr('接入文档', 'Docs') }}</a><router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ tr('模型广场', 'Model Plaza') }}</router-link></nav>
  </header>

  <main id="main">
    <section class="hero" id="top" aria-labelledby="hero-title">
      <div class="container hero-grid">
        <div class="hero-copy">
          <div class="eyebrow"><i aria-hidden="true"></i>{{ tr('统一 AI API 网关', 'Unified AI API gateway') }}<span>ONE GATEWAY</span></div>
          <h1 id="hero-title">{{ tr('让每一个 AI 模型', 'Every AI model,') }}<br><span class="gradient-text">{{ tr('触手可及', 'within reach') }}<svg class="title-spark" viewBox="0 0 32 32" fill="currentColor" aria-hidden="true"><path d="M16 1.5c.8 8.7 5.8 13.7 14.5 14.5-8.7.8-13.7 5.8-14.5 14.5C15.2 21.8 10.2 16.8 1.5 16 10.2 15.2 15.2 10.2 16 1.5Z"/></svg></span></h1>
          <p class="hero-subtitle">{{ tr('用一套 API 连接', 'Use one API for') }}<strong>Claude、GPT、Gemini</strong>{{ tr('等模型。密钥、账号池调度、用量计费与订阅配额，在同一个清晰的控制台里协同运转。', 'and more. Keys, account-pool routing, usage billing and subscription quotas work together in one clear console.') }}</p>
          <div class="hero-actions"><a class="btn btn-primary btn-lg" :href="primaryPath">{{ tr('立即开始使用', 'Start building now') }}<svg class="icon" aria-hidden="true"><use href="#i-arrow"/></svg></a><a class="btn btn-secondary btn-lg" href="#quickstart"><svg class="icon" aria-hidden="true"><use href="#i-code"/></svg>{{ tr('查看接入文档', 'View integration guide') }}</a></div>
          <ul class="hero-points"><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('统一请求格式', 'Unified request format') }}</li><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('账号池智能调度', 'Smart account-pool routing') }}</li><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('用量与额度清晰可见', 'Clear usage and quotas') }}</li></ul>
        </div>

        <div class="hero-visual">
          <div class="gateway-stage" role="img" :aria-label="tr('发光的元欣 AI 网关核心通过轨道连接 Claude、GPT 与 Gemini', 'A glowing AI gateway core connected to Claude, GPT and Gemini through orbits')">
            <div class="stage-glow" aria-hidden="true"></div>
            <svg class="orbit-svg" viewBox="0 0 600 600" fill="none" aria-hidden="true">
              <defs><linearGradient id="og-a" x1="76" y1="112" x2="528" y2="504" gradientUnits="userSpaceOnUse"><stop stop-color="#A78BFA" stop-opacity=".1"/><stop offset=".48" stop-color="#8B5CF6" stop-opacity=".5"/><stop offset="1" stop-color="#4CC3DD" stop-opacity=".16"/></linearGradient><linearGradient id="og-b" x1="120" y1="486" x2="494" y2="104" gradientUnits="userSpaceOnUse"><stop stop-color="#E78AC7" stop-opacity=".12"/><stop offset=".5" stop-color="#A78BFA" stop-opacity=".36"/><stop offset="1" stop-color="#54C4DC" stop-opacity=".1"/></linearGradient></defs>
              <circle cx="300" cy="300" r="241" stroke="url(#og-a)" stroke-width="1.2"/><circle class="orbit-dash" cx="300" cy="300" r="225" stroke="#9B83DB" stroke-opacity=".38" stroke-width="1.1" stroke-dasharray="3 12"/><ellipse cx="300" cy="300" rx="252" ry="156" transform="rotate(-19 300 300)" stroke="url(#og-b)" stroke-width="1.2"/><ellipse class="orbit-dash-reverse" cx="300" cy="300" rx="184" ry="258" transform="rotate(28 300 300)" stroke="#62BED4" stroke-opacity=".2" stroke-dasharray="2 15"/><circle cx="300" cy="300" r="181" stroke="url(#og-a)"/><path d="M86 354C154 326 193 286 230 226M382 380C431 424 477 443 526 438" stroke="url(#og-b)" stroke-width="1.2" stroke-dasharray="5 8"/><circle cx="86" cy="354" r="4" fill="#A78BFA" fill-opacity=".72"/><circle cx="526" cy="438" r="3.5" fill="#55BDD4" fill-opacity=".72"/><circle cx="466" cy="130" r="3" fill="#E78AC7" fill-opacity=".66"/>
            </svg>
            <div class="gateway-core" aria-hidden="true"><div class="core-halo"></div><div class="core-disc"><div class="core-content"><span class="core-logo"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 3.5 13.9 10l6.6 2-6.6 1.9L12 20.5l-1.9-6.6L3.5 12l6.6-2L12 3.5Z"/></svg></span><span class="core-overline">AI GATEWAY</span><strong>{{ tr('统一网关核心', 'Unified gateway core') }}</strong><span class="core-status">{{ tr('多模型连接', 'Multi-model connectivity') }}</span></div></div></div>
            <div class="model-badge badge-claude" aria-hidden="true"><span class="model-icon claude-color"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M12 4v16M5.1 8l13.8 8M18.9 8 5.1 16"/></svg></span><span><strong>Claude</strong><small>{{ tr('Anthropic · 对话与推理', 'Anthropic · Chat and reasoning') }}</small></span></div>
            <div class="model-badge badge-gpt" aria-hidden="true"><span class="model-icon gpt-color"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65"><path d="m12 3 7.8 4.5v9L12 21l-7.8-4.5v-9L12 3Z"/><path d="m12 8 3.6 2.1v3.8L12 16l-3.6-2.1v-3.8L12 8Z"/></svg></span><span><strong>GPT</strong><small>{{ tr('OpenAI · 通用与多模态', 'OpenAI · General and multimodal') }}</small></span></div>
            <div class="model-badge badge-gemini" aria-hidden="true"><span class="model-icon gemini-color"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2.5c.7 5.5 4 8.8 9.5 9.5-5.5.7-8.8 4-9.5 9.5-.7-5.5-4-8.8-9.5-9.5 5.5-.7 8.8-4 9.5-9.5Z"/></svg></span><span><strong>Gemini</strong><small>{{ tr('Google · 多模态能力', 'Google · Multimodal capabilities') }}</small></span></div>
            <span class="chip-api" aria-hidden="true">POST /v1</span>
          </div>
          <div class="visual-caption" aria-hidden="true"><strong>{{ tr('一个入口', 'One endpoint') }}</strong><i></i><span>{{ tr('多种模型', 'Many models') }}</span><i></i><span>{{ tr('概念视觉', 'Concept visual') }}</span></div>
        </div>
      </div>
    </section>

    <section class="section capabilities" id="capabilities" aria-labelledby="cap-title">
      <div class="container">
        <div class="section-head"><div><div class="eyebrow"><i aria-hidden="true"></i>{{ tr('全链路能力', 'End-to-end capabilities') }}</div><h2 id="cap-title">{{ tr('复杂留给网关，', 'Complexity stays with the gateway,') }}<br><span>{{ tr('简单留给你。', 'simplicity stays with you.') }}</span></h2></div><p>{{ tr('从第一次模型请求，到账号池运营、费用归集和订阅配额，元欣AI 将分散的环节收进一套清晰的工作流。', 'From the first model request to account-pool operations, cost aggregation and subscription quotas, the platform brings scattered steps into one clear workflow.') }}</p></div>
        <div class="bento-grid">
          <article class="bento-card span-7">
            <div class="card-top"><span class="card-icon"><svg class="icon"><use href="#i-layers"/></svg></span><span class="card-index">01 / UNIFIED API</span></div>
            <h3>{{ tr('一次接入，模型自由切换', 'One integration, freedom to switch models') }}</h3><p class="card-copy">{{ tr('沿用熟悉的请求方式，通过统一入口连接不同模型。业务代码不必为每一家供应商重新生长。', 'Keep familiar request patterns and connect different models through one endpoint, without rebuilding application code for every provider.') }}</p>
            <div class="flow-panel" aria-hidden="true"><div class="flow-label"><span>ONE ENDPOINT / MANY MODELS</span><span>{{ tr('统一请求格式', 'Unified request format') }}</span></div><div class="flow-row">
              <div class="flow-node"><span class="flow-node-icon"><svg class="icon"><use href="#i-code"/></svg></span><span><strong>{{ tr('你的应用', 'Your application') }}</strong><small>{{ tr('任意技术栈', 'Any tech stack') }}</small></span></div><span class="flow-arrow"></span>
              <div class="flow-node flow-core"><span class="flow-node-icon"><svg class="icon"><use href="#i-layers"/></svg></span><span><strong>{{ tr('元欣网关', 'Gateway') }}</strong><small>API · /v1</small></span></div><span class="flow-arrow"></span>
              <div class="flow-models"><span class="flow-model"><i></i>Claude</span><span class="flow-model"><i></i>GPT</span><span class="flow-model"><i></i>Gemini</span></div>
            </div></div>
          </article>

          <article class="bento-card span-5">
            <div class="card-top"><span class="card-icon cyan"><svg class="icon"><use href="#i-route"/></svg></span><span class="card-index">02 / ROUTING</span></div>
            <h3>{{ tr('账号池调度，从容分配请求', 'Route requests with a well-organized account pool') }}</h3><p class="card-copy">{{ tr('按账号池、权重与并发策略组织流量，让每一次请求走向合适的位置。', 'Organize traffic by pool, weight and concurrency policy so every request reaches a suitable destination.') }}</p>
            <div class="route-panel" :aria-label="tr('账号池路由策略示意', 'Account-pool routing policy illustration')"><div class="route-head"><span>{{ tr('路由策略', 'Routing policy') }}</span><span class="demo-tag">{{ tr('界面示意', 'UI preview') }}</span></div><div class="route-list">
              <div class="route-item active"><i class="radio"></i><span><strong>{{ tr('Claude 账号池 A', 'Claude pool A') }}</strong><small>{{ tr('优先调度 · 并发控制', 'Priority routing · Concurrency control') }}</small></span><span class="route-tag">{{ tr('优先', 'Priority') }}</span></div>
              <div class="route-item"><i class="radio"></i><span><strong>{{ tr('GPT 账号池 B', 'GPT pool B') }}</strong><small>{{ tr('权重分配 · 状态检查', 'Weighted distribution · Health checks') }}</small></span><span class="route-tag">{{ tr('备选', 'Backup') }}</span></div>
              <div class="route-item"><i class="radio"></i><span><strong>{{ tr('Gemini 备用池', 'Gemini backup pool') }}</strong><small>{{ tr('按策略切换与承接', 'Policy-based failover and capacity') }}</small></span><span class="route-tag">{{ tr('备用', 'Standby') }}</span></div>
            </div><div class="route-foot"><span>{{ tr('权重策略', 'Weights') }}</span><span>{{ tr('并发限制', 'Concurrency limits') }}</span><span>{{ tr('账号健康检查', 'Health checks') }}</span></div></div>
          </article>

          <article class="bento-card">
            <div class="card-top"><span class="card-icon cyan"><svg class="icon"><use href="#i-chart"/></svg></span><span class="card-index">03 / BILLING</span></div>
            <h3>{{ tr('每一笔用量，都清晰可见', 'Every token and cost, clearly visible') }}</h3><p class="card-copy">{{ tr('Token 用量与费用统一归集，让成本追踪从账单日提前到每一次调用。', 'Aggregate token usage and costs, and trace spending down to each request instead of waiting for the bill.') }}</p>
            <div class="metrics"><div><span class="metric-label">{{ tr('Token 用量', 'Token usage') }}<span class="demo-tag">{{ tr('演示', 'Demo') }}</span></span><strong class="metric-value">12.48M</strong></div><div><span class="metric-label">{{ tr('预估费用', 'Estimated cost') }}</span><strong class="metric-value">¥286.40</strong></div></div>
            <svg class="billing-chart" viewBox="0 0 340 94" preserveAspectRatio="none" aria-hidden="true"><defs><linearGradient id="ba" x1="0" y1="0" x2="0" y2="1"><stop stop-color="#8B5CF6" stop-opacity=".25"/><stop offset="1" stop-color="#8B5CF6" stop-opacity="0"/></linearGradient><linearGradient id="bl" x1="0" x2="1"><stop stop-color="#A78BFA"/><stop offset=".55" stop-color="#8B5CF6"/><stop offset="1" stop-color="#45BBD5"/></linearGradient></defs><path d="M0 78C24 74 35 61 58 65C82 69 93 48 116 51C139 54 151 65 174 54C197 43 207 28 231 34C255 40 267 24 289 20C309 16 323 22 340 12V94H0Z" fill="url(#ba)"/><path d="M0 78C24 74 35 61 58 65C82 69 93 48 116 51C139 54 151 65 174 54C197 43 207 28 231 34C255 40 267 24 289 20C309 16 323 22 340 12" fill="none" stroke="url(#bl)" stroke-width="2" stroke-linecap="round"/></svg><div class="chart-labels"><span>MON</span><span>WED</span><span>FRI</span><span>SUN</span></div>
          </article>

          <article class="bento-card">
            <div class="card-top"><span class="card-icon"><svg class="icon"><use href="#i-shield"/></svg></span><span class="card-index">04 / SECURITY</span></div>
            <h3>{{ tr('密钥有序，访问有界', 'Organized keys, bounded access') }}</h3><p class="card-copy">{{ tr('为不同项目与环境分配独立密钥，配合权限和额度边界，减少共用密钥带来的混乱。', 'Issue separate keys for projects and environments with permission and quota boundaries instead of sharing credentials.') }}</p>
            <div class="key-preview"><div class="key-row"><svg class="icon"><use href="#i-key"/></svg><code>sk-yx-••••••••••8F2A</code><span class="key-state">{{ tr('已启用', 'Enabled') }}</span></div><div class="permission-tags"><span>{{ tr('独立密钥', 'Independent keys') }}</span><span>{{ tr('模型权限', 'Model permissions') }}</span><span>{{ tr('额度限制', 'Quota limits') }}</span><span>{{ tr('脱敏展示', 'Masked display') }}</span></div></div>
          </article>

          <article class="bento-card">
            <div class="card-top"><span class="card-icon pink"><svg class="icon"><use href="#i-gauge"/></svg></span><span class="card-index">05 / SUBSCRIPTION</span></div>
            <h3>{{ tr('订阅与配额，节奏由你掌握', 'Subscriptions and quotas at your pace') }}</h3><p class="card-copy">{{ tr('把套餐、周期额度与使用进度放在一起，团队接下来能用多少，一眼就有答案。', 'Bring plans, periodic allowances and usage progress together so the team always knows what remains.') }}</p>
            <div class="quota-visual"><div class="quota-ring" role="img" :aria-label="tr('配额已使用百分之六十八，仅为演示', '68 percent of quota used, illustration only')"><strong>68%</strong></div><div class="quota-info"><strong>{{ tr('本周期配额消耗', 'Current-period quota usage') }}</strong><p>{{ tr('已用 680 万 / 总额 1,000 万 Tokens', '6.8M used / 10M total tokens') }}<br>{{ tr('以上数值仅为界面演示', 'Values shown are for interface demonstration only') }}</p><span class="quota-plan">{{ tr('团队套餐 · 概念示例', 'Team plan · Concept example') }}</span></div></div>
          </article>
        </div>
      </div>
    </section>

    <section class="section models" id="models" aria-labelledby="models-title">
      <div class="container"><div class="models-shell">
        <div class="models-intro"><div class="eyebrow"><i aria-hidden="true"></i>{{ tr('模型生态', 'Model ecosystem') }}</div><h2 id="models-title">{{ tr('模型各有所长，', 'Models have different strengths,') }}<br><span>{{ tr('入口始终如一。', 'the endpoint stays the same.') }}</span></h2><p>{{ tr('对话、推理、代码与多模态能力，不必再散落在不同后台。通过统一的模型目录与调用方式，把选择权还给业务。', 'Chat, reasoning, code and multimodal capabilities no longer need separate consoles. Choose the right model through one catalog and API pattern.') }}</p><ul class="check-list"><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('按场景选择更合适的模型', 'Choose models for each use case') }}</li><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('在同一处管理密钥与用量', 'Manage keys and usage in one place') }}</li><li><svg class="icon"><use href="#i-check"/></svg>{{ tr('模型版本与可用范围以控制台为准', 'Available versions and scope depend on your console') }}</li></ul><a class="text-link" href="#quickstart">{{ tr('从第一次调用开始', 'Start with your first request') }}<svg class="icon"><use href="#i-arrow"/></svg></a></div>
        <div class="model-panel" :aria-label="tr('模型生态列表示意', 'Model ecosystem list illustration')">
          <div class="model-head"><span>{{ tr('模型广场 · 概念预览', 'Model plaza · Concept preview') }}</span><span class="demo-tag">MODEL LIST</span></div>
          <div class="model-row"><span class="model-logo claude-color"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v16M5.1 8l13.8 8M18.9 8 5.1 16"/></svg></span><div><div class="model-name"><strong>Claude</strong><small>Anthropic</small></div><p class="model-description">{{ tr('适合对话、长文本与复杂推理场景', 'For chat, long context and complex reasoning') }}</p></div><div class="model-tags"><span>{{ tr('对话', 'Chat') }}</span><span>{{ tr('推理', 'Reasoning') }}</span></div></div>
          <div class="model-row"><span class="model-logo gpt-color"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65"><path d="m12 3 7.8 4.5v9L12 21l-7.8-4.5v-9L12 3Z"/><path d="m12 8 3.6 2.1v3.8L12 16l-3.6-2.1v-3.8L12 8Z"/></svg></span><div><div class="model-name"><strong>GPT</strong><small>OpenAI</small></div><p class="model-description">{{ tr('覆盖通用对话、代码与多模态任务', 'For general chat, code and multimodal tasks') }}</p></div><div class="model-tags"><span>{{ tr('通用', 'General') }}</span><span>{{ tr('多模态', 'Multimodal') }}</span></div></div>
          <div class="model-row"><span class="model-logo gemini-color"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2.5c.7 5.5 4 8.8 9.5 9.5-5.5.7-8.8 4-9.5 9.5-.7-5.5-4-8.8-9.5-9.5 5.5-.7 8.8-4 9.5-9.5Z"/></svg></span><div><div class="model-name"><strong>Gemini</strong><small>Google</small></div><p class="model-description">{{ tr('面向多模态理解与生成式体验', 'For multimodal understanding and generative experiences') }}</p></div><div class="model-tags"><span>{{ tr('多模态', 'Multimodal') }}</span><span>{{ tr('生成', 'Generation') }}</span></div></div>
          <p class="models-note">{{ tr('注：以上名称与能力仅用于界面概念展示，不代表当前已开通的模型、版本或计费方案。', 'Names and capabilities are illustrative only and do not represent currently enabled models, versions or pricing plans.') }}</p>
        </div>
      </div></div>
    </section>

    <section class="section quickstart" id="quickstart" aria-labelledby="quick-title">
      <div class="container">
        <div class="section-head"><div><div class="eyebrow"><i aria-hidden="true"></i>{{ tr('快速接入', 'Quick start') }}</div><h2 id="quick-title">{{ tr('三步之间，', 'Three steps,') }}<br><span>{{ tr('让请求抵达更多模型。', 'to reach more models.') }}</span></h2></div><p>{{ tr('保留熟悉的开发习惯，只调整密钥与网关地址。以下代码仅用于演示接入体验，实际参数请以项目文档为准。', 'Keep your development workflow and change only the key and gateway URL. The code below is illustrative; refer to project documentation for actual parameters.') }}</p></div>
        <div class="quickstart-grid">
          <ol class="steps">
            <li class="step"><span class="step-number">01</span><div><h3>{{ tr('创建专属密钥', 'Create a dedicated key') }}</h3><p>{{ tr('为项目或环境生成独立密钥，按需设置模型权限与使用额度。', 'Generate a key for each project or environment with model permissions and usage limits.') }}</p></div></li>
            <li class="step"><span class="step-number">02</span><div><h3>{{ tr('替换网关地址', 'Replace the gateway URL') }}</h3><p>{{ tr('将 Base URL 指向你的元欣AI 实例，不必重写已有业务流程。', 'Point the base URL to your gateway instance without rewriting existing application flows.') }}</p></div></li>
            <li class="step"><span class="step-number">03</span><div><h3>{{ tr('选择模型并发起请求', 'Choose a model and send a request') }}</h3><p>{{ tr('使用统一参数调用模型，同时查看用量、费用与配额。', 'Call models with a consistent format while tracking usage, cost and quotas.') }}</p></div></li>
            <li><a class="text-link" :href="docsHref">{{ tr('阅读完整接入文档', 'Read the full integration guide') }}<svg class="icon"><use href="#i-arrow"/></svg></a></li>
          </ol>
          <div class="code-window"><div class="code-head"><div class="dots" aria-hidden="true"><i></i><i></i><i></i></div><span>cURL</span><em>{{ tr('示例代码', 'Example') }}</em></div><div class="code-body"><pre><code><span class="tok-command">curl</span> https://gateway.example.com/v1/chat/completions \
  -H <span class="tok-string">"Authorization: Bearer $YUANXIN_API_KEY"</span> \
  -H <span class="tok-string">"Content-Type: application/json"</span> \
  -d <span class="tok-string">'{
    "model": "claude-sonnet",
    "messages": [
      { "role": "user", "content": "Hello" }
]
  }
'</span></code></pre></div><div class="code-foot">{{ tr('示例域名与模型名均为占位，请替换为实际配置。', 'Example domain and model name are placeholders. Replace them with your actual configuration.') }}</div></div>
        </div>
      </div>
    </section>
<section class="final-section" id="final-cta" aria-labelledby="final-title"><div class="container"><div class="final-card"><div class="final-content"><div class="eyebrow"><i aria-hidden="true"></i>START BUILDING</div><h2 id="final-title">{{ tr('让下一个好想法，', 'For your next big idea,') }}<br><span>{{ tr('少等待一次连接。', 'spend less time waiting on connections.') }}</span></h2><p>{{ tr('把模型接入、账号调度与用量运营交给元欣AI，将更多时间留给产品本身。', 'Leave model access, account routing and usage operations to the gateway, and focus more on your product.') }}</p><div class="final-actions"><a class="btn btn-primary btn-lg" :href="primaryPath">{{ isAuthenticated ? tr('进入控制台', 'Open console') : canRegister ? tr('创建账户', 'Create account') : tr('登录', 'Log in') }}<svg class="icon"><use href="#i-arrow"/></svg></a><a class="btn btn-secondary btn-lg" :href="isAuthenticated ? dashboardPath : '/login'">{{ tr('登录控制台', 'Open console') }}</a></div><p class="final-note">{{ tr('本页面为设计概念稿，所有数值、套餐与状态均为示意。', 'Metrics and plans shown on this page are for interface illustration only.') }}</p></div></div></div></section>
  </main>

  <footer class="site-footer"><div class="container"><div class="footer-main">
    <div class="footer-brand"><a class="brand" href="/"><span class="brand-mark"><img v-if="siteLogo" :src="siteLogo" alt="" style="width:100%;height:100%;object-fit:contain" /><svg v-else viewBox="0 0 24 24" fill="currentColor"><path d="M12 3.5 13.9 10l6.6 2-6.6 1.9L12 20.5l-1.9-6.6L3.5 12l6.6-2L12 3.5Z"/></svg></span><span class="brand-copy"><strong>{{ siteName }}</strong><small>AI Gateway</small></span></a><p>{{ tr('统一 AI API 网关，连接模型、账号、密钥与用量，让 AI 能力更容易被产品使用。', 'A unified AI API gateway connecting models, accounts, keys and usage, making AI capabilities easier to build into products.') }}</p></div>
    <div class="footer-column"><h3>{{ tr('产品', 'Product') }}</h3><ul><li><a href="#capabilities">{{ tr('核心能力', 'Capabilities') }}</a></li><li><a href="#quickstart">{{ tr('快速接入', 'Quick start') }}</a></li><li><a href="#models">{{ tr('模型生态', 'Model ecosystem') }}</a></li></ul></div>
    <div class="footer-column"><h3>{{ tr('资源', 'Resources') }}</h3><ul><li><a href="#quickstart">{{ tr('接入文档', 'Integration guide') }}</a></li><li><a href="#quickstart">{{ tr('API 示例', 'API example') }}</a></li><li><a href="#final-cta">{{ tr('开始使用', 'Get started') }}</a></li></ul></div>
    <div class="footer-column"><h3>{{ tr('账户', 'Account') }}</h3><ul><li><a :href="isAuthenticated ? dashboardPath : '/login'">{{ isAuthenticated ? tr('控制台', 'Console') : tr('登录', 'Log in') }}</a></li><li v-if="!isAuthenticated && canRegister"><a href="/register">{{ tr('注册', 'Register') }}</a></li></ul></div>
  </div><div class="footer-bottom"><p>© {{ currentYear }} {{ siteName }}</p></div></div></footer>

  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { useAuthStore, useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const isZh = computed(() => locale.value.startsWith('zh'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
const canRegister = computed(() => appStore.cachedPublicSettings?.registration_enabled === true)
const primaryPath = computed(() => (isAuthenticated.value ? dashboardPath.value : canRegister.value ? '/register' : '/login'))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const modelPlazaRequiresAuth = computed(() => appStore.cachedPublicSettings?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '元欣AI')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const docsHref = computed(() => docUrl.value || '#quickstart')
const currentYear = computed(() => new Date().getFullYear())

function tr(zh: string, en: string): string {
  return isZh.value ? zh : en
}

onMounted(() => {
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>

    .c-page{position:relative;isolation:isolate;--ink:#19162b;--muted:#68627b;--faint:#8d849d;--violet:#7957e8;--line:rgba(105,91,145,.14);--glass:rgba(255,255,255,.66);--shadow:0 24px 70px -34px rgba(62,48,112,.25);--sans:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;--mono:"SFMono-Regular",Consolas,"Liberation Mono",Menlo,monospace}
*,*::before,*::after{box-sizing:border-box}
.c-page [id]{scroll-margin-top:118px}
.c-page{min-width:320px;margin:0;overflow-x:clip;color:var(--ink);background:#f7f7fc;font-family:var(--sans);font-size:16px;line-height:1.65;-webkit-font-smoothing:antialiased}
h1,h2,h3,p,ul,ol{margin:0}
ul,ol{padding:0;list-style:none}
a{color:inherit;text-decoration:none}
svg{display:block;max-width:100%}
button{font:inherit}
::selection{background:rgba(196,181,253,.55)}
:focus-visible{outline:3px solid rgba(121,87,232,.48);outline-offset:3px}
.skip{position:fixed;top:10px;left:16px;z-index:999;padding:10px 16px;border-radius:12px;color:#fff;background:var(--ink);font-size:13px;transform:translateY(-160%)}
.skip:focus{transform:none}
.icon{width:18px;height:18px;flex:0 0 auto}
.container{width:min(1200px,calc(100% - 48px));margin-inline:auto}
.section{position:relative;padding:92px 0}
.aurora{position:fixed;inset:0;z-index:0;overflow:hidden;pointer-events:none;background:radial-gradient(ellipse 55% 48% at 8% -4%,rgba(190,170,255,.38),transparent 70%),radial-gradient(ellipse 50% 45% at 98% 2%,rgba(111,218,239,.28),transparent 72%),radial-gradient(ellipse 45% 38% at 52% 42%,rgba(244,157,207,.13),transparent 72%)}
.aurora::after{content:"";position:absolute;inset:0;opacity:.45;background-image:linear-gradient(rgba(83,70,125,.035) 1px,transparent 1px),linear-gradient(90deg,rgba(83,70,125,.035) 1px,transparent 1px);background-size:68px 68px;-webkit-mask-image:linear-gradient(#000,transparent 76%);mask-image:linear-gradient(#000,transparent 76%)}
header,main,footer{position:relative;z-index:1}
.site-header{position:sticky;top:14px;z-index:50;padding:14px 24px 0}
.nav-shell{display:flex;align-items:center;width:min(1200px,100%);height:64px;margin:auto;padding:8px 10px 8px 17px;border:1px solid rgba(255,255,255,.94);border-radius:21px;background:rgba(255,255,255,.72);box-shadow:0 16px 48px -28px rgba(58,45,105,.26),inset 0 1px 0 #fff;-webkit-backdrop-filter:blur(22px) saturate(150%);backdrop-filter:blur(22px) saturate(150%)}
.brand{display:inline-flex;align-items:center;gap:10px;flex:0 0 auto}
.brand-mark{display:grid;width:37px;height:37px;place-items:center;border-radius:12px;color:#fff;background:linear-gradient(140deg,#8264f4,#8b5cf6 50%,#55b9dc);box-shadow:0 8px 18px -8px rgba(121,87,232,.72),inset 0 1px 0 rgba(255,255,255,.4)}
.brand-mark svg{width:21px;height:21px}
.brand-copy{display:flex;align-items:baseline;gap:8px;white-space:nowrap}
.brand-copy strong{font-size:16px;font-weight:720;letter-spacing:-.03em}
.brand-copy small{color:var(--faint);font-size:10px;font-weight:600;letter-spacing:.07em}
.nav-links{display:flex;gap:2px;margin-inline:auto}
.nav-links a,.nav-login{padding:9px 15px;border-radius:12px;color:#565069;font-size:13.5px;font-weight:500;transition:.18s}
.nav-links a:hover,.nav-login:hover{color:var(--violet-deep,#6543d6);background:rgba(255,255,255,.8)}
.nav-actions{display:flex;align-items:center;gap:9px}
.nav-login{padding-inline:11px}
.mobile-links{display:none;width:min(1200px,calc(100% - 28px));margin:8px auto 0;padding:5px;border:1px solid rgba(255,255,255,.9);border-radius:15px;background:rgba(255,255,255,.72);box-shadow:0 12px 32px -24px rgba(58,45,105,.3);-webkit-backdrop-filter:blur(18px);backdrop-filter:blur(18px)}
.mobile-links a{flex:1;padding:7px 4px;border-radius:10px;color:#625a72;font-size:12px;text-align:center}
.mobile-links a:hover{background:#f3effb}
.btn{display:inline-flex;min-height:48px;align-items:center;justify-content:center;gap:9px;padding:0 22px;border:1px solid transparent;border-radius:15px;font-size:14px;font-weight:620;line-height:1;white-space:nowrap;transition:transform .18s,box-shadow .18s,background .18s,border-color .18s}
.btn .icon{width:17px;height:17px}
.btn-primary{color:#fff;background:linear-gradient(135deg,#7655ef,#8a5cf4 48%,#568fe8);box-shadow:0 12px 26px -12px rgba(113,81,226,.72),inset 0 1px 0 rgba(255,255,255,.3)}
.btn-primary:hover{transform:translateY(-2px);box-shadow:0 17px 32px -13px rgba(113,81,226,.8)}
.btn-primary:hover .icon{transform:translateX(3px)}
.btn-secondary{border-color:rgba(105,91,145,.16);color:#37324b;background:rgba(255,255,255,.68);box-shadow:inset 0 1px 0 #fff}
.btn-secondary:hover{border-color:rgba(121,87,232,.28);background:#fff;transform:translateY(-2px)}
.btn-lg{min-height:53px;padding-inline:27px;border-radius:17px}
.btn-sm{min-height:40px;padding-inline:15px;border-radius:12px;font-size:12.5px}
.eyebrow{display:inline-flex;align-items:center;gap:9px;padding:8px 13px;border:1px solid rgba(255,255,255,.94);border-radius:999px;color:#685493;background:rgba(255,255,255,.58);box-shadow:0 8px 24px -18px rgba(76,57,130,.35),inset 0 1px 0 #fff;font-size:11.5px;font-weight:650;letter-spacing:.06em}
.eyebrow i{width:7px;height:7px;border-radius:50%;background:linear-gradient(135deg,#8b5cf6,#45c3dc);box-shadow:0 0 0 4px rgba(139,92,246,.1)}
.eyebrow span{padding-left:9px;border-left:1px solid var(--line);color:#9188a5;font-size:9px;letter-spacing:.14em}
.demo-tag{display:inline-flex;padding:3px 7px;border:1px solid rgba(121,87,232,.12);border-radius:999px;color:#81739f;background:rgba(139,92,246,.06);font-size:9px;font-weight:600;white-space:nowrap}
.section-head{display:grid;grid-template-columns:1.1fr .9fr;gap:48px;align-items:end;margin-bottom:42px}
.section-head h2{margin-top:18px;font-size:clamp(2.2rem,3.6vw,3.25rem);font-weight:710;line-height:1.18;letter-spacing:-.055em}
.section-head h2 span,.gradient-text{color:transparent;background:linear-gradient(105deg,#6f4de1,#9a63dc 48%,#35a6c9);-webkit-background-clip:text;background-clip:text}
.section-head>p{max-width:440px;justify-self:end;padding-bottom:7px;color:var(--muted);font-size:14.5px;line-height:1.9}
/* Hero */
    .hero{padding:66px 0 38px}
.hero-grid{display:grid;grid-template-columns:minmax(0,1.06fr) minmax(430px,.94fr);gap:34px;align-items:center;min-height:590px}
.hero-copy{position:relative;z-index:3;padding:30px 0 24px}
.hero h1{margin-top:24px;font-size:clamp(3.45rem,5.15vw,4.65rem);font-weight:730;line-height:1.08;letter-spacing:-.065em}
.gradient-text{position:relative;display:inline-block;padding-right:.08em}
.title-spark{position:absolute;top:-8px;right:-40px;width:31px;height:31px;color:#e58ac6}
.hero-subtitle{max-width:540px;margin-top:25px;color:var(--muted);font-size:16.5px;line-height:1.9}
.hero-subtitle strong{color:#37324b;font-weight:620}
.hero-actions{display:flex;flex-wrap:wrap;gap:12px;margin-top:32px}
.hero-points{display:flex;flex-wrap:wrap;gap:12px 21px;margin-top:27px;color:#716a82;font-size:12px}
.hero-points li{display:flex;align-items:center;gap:6px}
.hero-points .icon{width:15px;height:15px;color:#8264df}
.hero-visual{position:relative;display:flex;min-width:0;flex-direction:column;align-items:center}
.gateway-stage{position:relative;width:min(100%,560px);aspect-ratio:1}
.stage-glow{position:absolute;inset:12%;border-radius:50%;background:radial-gradient(circle at 42% 38%,rgba(167,139,250,.34),transparent 45%),radial-gradient(circle at 66% 62%,rgba(80,205,226,.2),transparent 48%),radial-gradient(circle at 60% 30%,rgba(244,157,207,.17),transparent 45%);filter:blur(38px)}
.orbit-svg{position:absolute;inset:0;width:100%;height:100%}
.orbit-dash{animation:dash 20s linear infinite}
.orbit-dash-reverse{animation:dash-reverse 26s linear infinite}
.gateway-core{position:absolute;top:50%;left:50%;z-index:3;display:grid;width:190px;height:190px;place-items:center;transform:translate(-50%,-50%)}
.core-halo{position:absolute;inset:-50px;border-radius:50%;background:radial-gradient(circle,rgba(139,92,246,.3),rgba(74,190,220,.12) 45%,transparent 70%);filter:blur(18px);animation:breathe 5.5s ease-in-out infinite}
.core-disc{position:relative;display:grid;width:174px;height:174px;place-items:center;overflow:hidden;border:1px solid #fff;border-radius:50%;background:radial-gradient(circle at 31% 20%,#fff,rgba(246,243,255,.97) 43%,rgba(231,246,252,.97));box-shadow:0 32px 70px -24px rgba(91,66,184,.48),inset 0 1px 0 #fff,inset 0 -24px 44px rgba(121,87,232,.08)}
.core-disc::before{content:"";position:absolute;inset:9px;border:1px solid rgba(121,87,232,.13);border-radius:50%}
.core-content{position:relative;z-index:2;text-align:center}
.core-logo{display:grid;width:49px;height:49px;margin:0 auto 10px;place-items:center;border-radius:16px;color:#fff;background:linear-gradient(140deg,#8060f1,#8a5cf6 52%,#4ab7d7);box-shadow:0 10px 22px -9px rgba(121,87,232,.75)}
.core-logo svg{width:26px;height:26px}
.core-overline{display:block;color:#9489aa;font-size:8px;font-weight:700;letter-spacing:.18em}
.core-content strong{display:block;margin-top:3px;font-size:14px;letter-spacing:-.02em}
.core-status{display:inline-flex;margin-top:9px;padding:4px 8px;border-radius:999px;color:#7c6e96;background:rgba(255,255,255,.68);font-size:8.5px}
.model-badge{position:absolute;z-index:4;display:flex;min-width:139px;align-items:center;gap:10px;padding:10px 13px;border:1px solid rgba(255,255,255,.96);border-radius:17px;background:rgba(255,255,255,.78);box-shadow:0 18px 42px -20px rgba(55,43,99,.3),inset 0 1px 0 #fff;-webkit-backdrop-filter:blur(18px);backdrop-filter:blur(18px);animation:float-a 6s ease-in-out infinite}
.model-badge:nth-of-type(2){animation-name:float-b;animation-duration:7s}
.model-badge:nth-of-type(3){animation-name:float-c;animation-duration:6.8s}
.model-icon{display:grid;width:32px;height:32px;flex:0 0 auto;place-items:center;border-radius:10px}
.model-icon svg{width:19px;height:19px}
.model-badge strong{display:block;font-size:12px;line-height:1.25}
.model-badge small{display:block;margin-top:2px;color:#8b839a;font-size:9px}
.claude-color{color:#c8755e;background:rgba(222,132,105,.11)}
.gpt-color{color:#4f8f83;background:rgba(79,143,131,.1)}
.gemini-color{color:#7164d8;background:linear-gradient(135deg,rgba(121,87,232,.11),rgba(66,184,216,.11))}
.badge-claude{top:12%;left:1%}
.badge-gpt{top:24%;right:-1%}
.badge-gemini{bottom:14%;left:4%}
.chip-api{position:absolute;right:7%;bottom:12%;z-index:4;padding:8px 11px;border:1px solid #fff;border-radius:12px;color:#756b8c;background:rgba(255,255,255,.66);font:9px var(--mono)}
.visual-caption{display:flex;gap:8px;margin-top:-7px;color:#888097;font-size:10.5px}
.visual-caption strong{color:#6d6285}
.visual-caption i{width:1px;height:15px;background:var(--line)}
/* Bento */
    .capabilities{padding-top:76px}
.bento-grid{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:18px}
.bento-card{position:relative;display:flex;min-width:0;flex-direction:column;grid-column:span 4;padding:28px;overflow:hidden;border:1px solid rgba(255,255,255,.92);border-radius:28px;background:linear-gradient(145deg,rgba(255,255,255,.82),rgba(255,255,255,.55));box-shadow:var(--shadow),inset 0 1px 0 #fff;-webkit-backdrop-filter:blur(20px);backdrop-filter:blur(20px);transition:transform .22s,border-color .22s,box-shadow .22s}
.bento-card:hover{transform:translateY(-4px);border-color:rgba(196,181,253,.72);box-shadow:0 32px 76px -38px rgba(62,48,112,.3)}
.bento-card::before{content:"";position:absolute;top:-140px;right:-110px;width:300px;height:300px;border-radius:50%;background:radial-gradient(circle,rgba(196,181,253,.18),transparent 68%)}
.span-7{grid-column:span 7}
.span-5{grid-column:span 5}
.card-top{position:relative;display:flex;align-items:center;justify-content:space-between;margin-bottom:21px}
.card-icon{display:grid;width:41px;height:41px;place-items:center;border:1px solid #fff;border-radius:13px;color:#7958d9;background:linear-gradient(140deg,rgba(139,92,246,.12),rgba(82,189,216,.09));box-shadow:inset 0 1px 0 #fff}
.card-icon.cyan{color:#318fa7;background:linear-gradient(140deg,rgba(66,184,216,.12),rgba(139,92,246,.07))}
.card-icon.pink{color:#bd6d9f;background:linear-gradient(140deg,rgba(231,138,199,.13),rgba(139,92,246,.07))}
.card-index{color:#a098ae;font:600 9px var(--mono);letter-spacing:.13em}
.bento-card h3{position:relative;font-size:21px;font-weight:680;line-height:1.35;letter-spacing:-.035em}
.bento-card:first-child h3,.bento-card:nth-child(2) h3{font-size:24px}
.card-copy{position:relative;margin-top:9px;color:var(--muted);font-size:13px;line-height:1.85}
.flow-panel,.route-panel,.key-preview{position:relative;margin-top:24px;padding:16px;border:1px solid rgba(111,96,151,.1);border-radius:20px;background:rgba(247,245,253,.68);box-shadow:inset 0 1px 0 #fff}
.flow-label,.route-head{display:flex;justify-content:space-between;gap:12px;margin-bottom:15px;color:#9a91aa;font:8.5px var(--mono);letter-spacing:.11em}
.flow-label span:last-child{color:#897ba2;font-family:var(--sans);letter-spacing:0}
.flow-row{display:grid;grid-template-columns:1fr 28px 1.15fr 28px .9fr;align-items:center;gap:5px}
.flow-node{display:flex;min-width:0;align-items:center;gap:8px}
.flow-node-icon{display:grid;width:33px;height:33px;flex:0 0 auto;place-items:center;border:1px solid rgba(111,96,151,.1);border-radius:10px;color:#7a6a98;background:#fff}
.flow-node-icon .icon{width:16px}
.flow-node strong{display:block;font-size:11px;white-space:nowrap}
.flow-node small{display:block;color:#9890a6;font-size:8.5px;white-space:nowrap}
.flow-core .flow-node-icon{color:#fff;background:linear-gradient(140deg,#8060ef,#55b6d4)}
.flow-arrow{position:relative;height:1px;background:linear-gradient(90deg,rgba(167,139,250,.36),#9279d8)}
.flow-arrow::after{content:"";position:absolute;top:-3px;right:0;width:6px;height:6px;border-top:1.5px solid #9279d8;border-right:1.5px solid #9279d8;transform:rotate(45deg)}
.flow-models{display:flex;flex-direction:column;gap:4px}
.flow-model{display:flex;align-items:center;gap:6px;padding:4px 7px;border-radius:7px;color:#655d76;background:rgba(255,255,255,.7);font-size:9px;white-space:nowrap}
.flow-model i{width:5px;height:5px;border-radius:50%;background:#d58b73}
.flow-model:nth-child(2) i{background:#64a397}
.flow-model:nth-child(3) i{background:#7d70dc}
.route-panel{padding:15px}
.route-head{margin-bottom:11px;padding-inline:3px;font-family:var(--sans);font-size:9.5px;font-weight:600;letter-spacing:.04em}
.route-list{display:grid;gap:7px}
.route-item{display:grid;grid-template-columns:16px 1fr auto;gap:9px;align-items:center;padding:10px 11px;border:1px solid rgba(111,96,151,.075);border-radius:12px;background:rgba(255,255,255,.58)}
.route-item.active{border-color:rgba(121,87,232,.23);background:#fff}
.radio{width:13px;height:13px;border:1.5px solid #c9c1d8;border-radius:50%}
.active .radio{border:4px solid #8b68e7}
.route-item strong{display:block;font-size:11px;line-height:1.35}
.route-item small{display:block;color:#9890a5;font-size:8.5px}
.route-tag{padding:3px 7px;border-radius:999px;color:#8a7da0;background:rgba(139,92,246,.06);font-size:8.5px}
.active .route-tag{color:#7558c7;background:rgba(139,92,246,.1)}
.route-foot{display:flex;flex-wrap:wrap;gap:7px 13px;margin-top:11px;color:#9890a4;font-size:8.5px}
.metrics{display:flex;gap:30px;margin-top:23px}
.metric-label{display:flex;align-items:center;gap:7px;color:#8c8499;font-size:10px}
.metric-value{display:block;margin-top:4px;font:650 clamp(1.45rem,2.1vw,1.85rem)/1.2 var(--mono);letter-spacing:-.055em}
.billing-chart{width:100%;height:94px;margin-top:14px}
.chart-labels{display:flex;justify-content:space-between;color:#a198ad;font:8px var(--mono)}
.key-preview{padding:14px}
.key-row{display:flex;align-items:center;gap:9px;padding:10px;border:1px solid rgba(111,96,151,.08);border-radius:12px;background:rgba(255,255,255,.8)}
.key-row .icon{width:16px;color:#8972c9}
.key-row code{min-width:0;overflow:hidden;font:10px var(--mono);text-overflow:ellipsis;white-space:nowrap}
.key-state{margin-left:auto;padding:3px 7px;border-radius:999px;color:#748c83;background:rgba(86,160,137,.09);font-size:8px;white-space:nowrap}
.permission-tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:10px}
.permission-tags span{padding:5px 8px;border-radius:8px;color:#857b95;background:rgba(255,255,255,.48);font-size:8.5px}
.quota-visual{display:flex;align-items:center;gap:20px;margin-top:24px}
.quota-ring{position:relative;display:grid;width:102px;height:102px;flex:0 0 auto;place-items:center;border-radius:50%;background:conic-gradient(#8b68e7 0 245deg,#e8e2f2 245deg);box-shadow:0 12px 28px -18px rgba(121,87,232,.5)}
.quota-ring::before{content:"";position:absolute;inset:8px;border-radius:50%;background:#fbfaff}
.quota-ring strong{position:relative;font:650 19px var(--mono);letter-spacing:-.06em}
.quota-info strong{font-size:12px}
.quota-info p{margin-top:4px;color:#938a9f;font-size:9.5px}
.quota-plan{display:inline-flex;margin-top:9px;padding:4px 8px;border-radius:999px;color:#a06c8e;background:rgba(231,138,199,.08);font-size:8.5px}
/* Models */
    .models{padding-top:70px}
.models-shell{position:relative;display:grid;grid-template-columns:.84fr 1.16fr;gap:58px;align-items:center;overflow:hidden;padding:52px;border:1px solid rgba(255,255,255,.92);border-radius:38px;background:linear-gradient(135deg,rgba(255,255,255,.74),rgba(246,243,255,.55));box-shadow:var(--shadow),inset 0 1px 0 #fff;-webkit-backdrop-filter:blur(22px);backdrop-filter:blur(22px)}
.models-shell::before{content:"";position:absolute;bottom:-260px;left:-170px;width:570px;height:570px;border-radius:50%;background:radial-gradient(circle,rgba(196,181,253,.28),transparent 68%)}
.models-intro{position:relative;z-index:1}
.models-intro h2{margin-top:18px;font-size:clamp(2.15rem,3.3vw,3rem);line-height:1.2;letter-spacing:-.055em}
.models-intro h2 span{color:transparent;background:linear-gradient(105deg,#704ee0,#9b61da,#35a7ca);-webkit-background-clip:text;background-clip:text}
.models-intro>p{margin-top:19px;color:var(--muted);font-size:14px;line-height:1.9}
.check-list{display:grid;gap:11px;margin-top:23px}
.check-list li{display:flex;align-items:center;gap:9px;color:#625a72;font-size:12.5px}
.check-list .icon{width:16px;color:#8264df}
.text-link{display:inline-flex;align-items:center;gap:7px;margin-top:27px;color:#6e4fd0;font-size:12.5px;font-weight:650}
.text-link .icon{width:15px;transition:transform .18s}
.text-link:hover .icon{transform:translateX(3px)}
.model-panel{position:relative;z-index:1;padding:17px;border:1px solid #fff;border-radius:26px;background:rgba(255,255,255,.66);box-shadow:0 24px 54px -32px rgba(62,48,112,.26),inset 0 1px 0 #fff}
.model-head{display:flex;justify-content:space-between;gap:12px;padding:4px 7px 13px;color:#81788f;font-size:10px;font-weight:600}
.model-row{display:grid;grid-template-columns:44px 1fr auto;gap:13px;align-items:center;padding:15px 8px;border-top:1px solid var(--line)}
.model-row:last-of-type{border-bottom:1px solid var(--line)}
.model-logo{display:grid;width:44px;height:44px;place-items:center;border-radius:14px;box-shadow:inset 0 1px 0 #fff}
.model-logo svg{width:23px;height:23px}
.model-name{display:flex;flex-wrap:wrap;align-items:baseline;gap:7px}
.model-name strong{font-size:14px}
.model-name small{color:#9a91a5;font-size:9px}
.model-description{color:#8a8195;font-size:10.5px}
.model-tags{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:5px;max-width:155px}
.model-tags span{padding:4px 7px;border-radius:7px;color:#82788f;background:rgba(247,245,253,.72);font-size:8.5px;white-space:nowrap}
.models-note{margin:12px 7px 2px;color:#9b92a5;font-size:9.5px}
/* Code and status */
    .quickstart{padding-top:72px}
.quickstart-grid{display:grid;grid-template-columns:.78fr 1.22fr;gap:54px;align-items:start;margin-top:44px}
.steps{display:grid}
.step{position:relative;display:grid;grid-template-columns:44px 1fr;gap:16px;padding-bottom:30px}
.step:not(:last-child)::after{content:"";position:absolute;top:47px;bottom:5px;left:21px;width:1px;background:linear-gradient(rgba(139,92,246,.26),transparent)}
.step-number{display:grid;width:44px;height:44px;place-items:center;border:1px solid #fff;border-radius:14px;color:#795bcd;background:rgba(255,255,255,.66);box-shadow:inset 0 1px 0 #fff;font:650 11px var(--mono)}
.step h3{padding-top:3px;font-size:16px;letter-spacing:-.025em}
.step p{margin-top:7px;color:var(--muted);font-size:12.5px;line-height:1.85}
.steps .text-link{margin:0 0 0 60px}
.code-window{position:relative;min-width:0;overflow:hidden;border:1px solid rgba(255,255,255,.1);border-radius:26px;color:#ece8f6;background:#171426;box-shadow:0 36px 80px -34px rgba(32,24,65,.62)}
.code-window::before{content:"";position:absolute;top:-190px;right:-100px;width:430px;height:430px;border-radius:50%;background:radial-gradient(circle,rgba(126,87,232,.22),transparent 68%)}
.code-head{position:relative;display:flex;align-items:center;gap:14px;padding:16px 19px;border-bottom:1px solid rgba(255,255,255,.075)}
.dots{display:flex;gap:6px}
.dots i{width:8px;height:8px;border-radius:50%;background:rgba(255,255,255,.16)}
.dots i:first-child{background:rgba(231,138,199,.62)}
.dots i:nth-child(2){background:rgba(240,196,116,.58)}
.dots i:last-child{background:rgba(89,190,174,.56)}
.code-head span{color:#9e96b1;font:10.5px var(--mono)}
.code-head em{margin-left:auto;color:#777087;font-size:9px;font-style:normal}
.code-body{position:relative;padding:24px;overflow-x:auto}
.code-body pre{margin:0;color:#d9d3e5;font:12px/1.85 var(--mono);tab-size:2}
.code-body code{font:inherit;white-space:pre}
.tok-command{color:#c7b8f3}
.tok-string{color:#a8d8ce}
.tok-key{color:#d5b4e8}
.code-foot{padding:0 23px 19px;color:#8f879f;font-size:9.5px}
.status-section{padding:8px 0 20px}
.status-bar{display:flex;align-items:center;gap:26px;padding:17px 21px;border:1px solid rgba(255,255,255,.88);border-radius:19px;background:rgba(255,255,255,.5);box-shadow:inset 0 1px 0 #fff;-webkit-backdrop-filter:blur(16px);backdrop-filter:blur(16px)}
.status-title{display:flex;align-items:center;gap:8px;flex:0 0 auto}
.status-title i{width:7px;height:7px;border-radius:50%;background:#9a82d8;box-shadow:0 0 0 4px rgba(154,130,216,.1)}
.status-title strong{font-size:11.5px}
.status-items{display:flex;gap:24px}
.status-items span{color:#8a8197;font-size:10.5px;white-space:nowrap}
.status-items b{margin-left:5px;color:#746783;font-weight:550}
.status-disclaimer{margin-left:auto;color:#9a91a4;font-size:9.5px;text-align:right}
/* Final and footer */
    .final-section{padding:66px 0 88px}
.final-card{position:relative;overflow:hidden;padding:78px 32px 70px;border:1px solid #fff;border-radius:38px;background:linear-gradient(135deg,rgba(255,255,255,.88),rgba(246,241,255,.72) 52%,rgba(235,248,252,.72));box-shadow:0 34px 90px -46px rgba(67,49,121,.32),inset 0 1px 0 #fff;text-align:center}
.final-card::before,.final-card::after{content:"";position:absolute;border-radius:50%;pointer-events:none}
.final-card::before{top:-260px;left:-120px;width:540px;height:540px;background:radial-gradient(circle,rgba(190,164,255,.3),transparent 68%)}
.final-card::after{right:-170px;bottom:-310px;width:600px;height:600px;background:radial-gradient(circle,rgba(111,211,229,.24),transparent 68%)}
.final-content{position:relative;z-index:1}
.final-card h2{margin-top:20px;font-size:clamp(2.35rem,4.3vw,3.85rem);line-height:1.16;letter-spacing:-.06em}
.final-card h2 span{color:transparent;background:linear-gradient(105deg,#6d49df,#9a5edc,#2fa7c8);-webkit-background-clip:text;background-clip:text}
.final-content>p{max-width:520px;margin:20px auto 0;color:var(--muted);font-size:14.5px}
.final-actions{display:flex;flex-wrap:wrap;justify-content:center;gap:12px;margin-top:31px}
.final-note{margin-top:22px;color:#9990a6;font-size:10px}
.site-footer{padding-bottom:34px}
.footer-main{display:grid;grid-template-columns:1.5fr repeat(3,.65fr);gap:42px;padding:47px 0 38px;border-top:1px solid rgba(105,91,145,.13)}
.footer-brand p{max-width:330px;margin-top:16px;color:#7e768d;font-size:12px}
.footer-column h3{margin-bottom:13px;color:#4c435d;font-size:11px;letter-spacing:.06em}
.footer-column ul{display:grid;gap:8px}
.footer-column a{color:#82798e;font-size:12px}
.footer-column a:hover{color:var(--violet)}
.footer-bottom{display:flex;justify-content:space-between;gap:20px;padding-top:22px;border-top:1px solid rgba(105,91,145,.09);color:#9a92a4;font-size:10px}
.footer-bottom p:last-child{text-align:right}
@keyframes float-a{0%,100%{transform:translateY(0) rotate(-1deg)}
50%{transform:translateY(-10px) rotate(1deg)}
}
@keyframes float-b{0%,100%{transform:translateY(0) rotate(1deg)}
50%{transform:translateY(9px) rotate(-1deg)}
}
@keyframes float-c{0%,100%{transform:translateY(0) rotate(.5deg)}
50%{transform:translateY(-8px) rotate(-1.5deg)}
}
@keyframes breathe{50%{opacity:1;transform:scale(1.06)}
}
@keyframes dash{to{stroke-dashoffset:-180}
}
@keyframes dash-reverse{to{stroke-dashoffset:190}
}
@media(max-width:1120px){.hero-grid{grid-template-columns:1fr 400px;gap:18px}
.hero h1{font-size:clamp(3.2rem,5.2vw,4rem)}
.gateway-core{width:174px;height:174px}
.core-disc{width:160px;height:160px}
.model-badge{min-width:128px;padding:9px 11px}
.models-shell{gap:38px;padding:42px}
.model-row{grid-template-columns:42px 1fr}
.model-tags{grid-column:2;justify-content:flex-start;max-width:none;margin-top:-5px}
.quickstart-grid{gap:38px}
}
@media(max-width:960px){.section{padding:78px 0}
.hero{padding-top:46px}
.hero-grid{grid-template-columns:1fr;gap:20px}
.hero-copy{max-width:720px;padding-bottom:0}
.hero h1{font-size:clamp(3.5rem,8vw,4.7rem)}
.hero-visual{margin-top:-8px}
.gateway-stage{width:min(100%,520px)}
.visual-caption{margin-top:-18px}
.section-head{grid-template-columns:1fr;gap:20px}
.section-head>p{max-width:600px;justify-self:start}
.span-7,.span-5{grid-column:span 12}
.bento-card:not(.span-7):not(.span-5){grid-column:span 6}
.bento-card:last-child{grid-column:span 12}
.models-shell{grid-template-columns:1fr;gap:36px}
.model-row{grid-template-columns:44px 1fr auto}
.model-tags{grid-column:auto;justify-content:flex-end;max-width:155px;margin-top:0}
.quickstart-grid{grid-template-columns:1fr}
.steps{grid-template-columns:repeat(3,1fr);gap:18px}
.step{grid-template-columns:40px 1fr;gap:12px;padding-bottom:0}
.step:not(:last-child)::after{display:none}
.step-number{width:40px;height:40px}
.steps .text-link{grid-column:1/-1;margin-left:0}
.status-bar{flex-wrap:wrap;gap:13px 22px}
.status-disclaimer{width:100%;margin-left:0;text-align:left}
.footer-main{grid-template-columns:1.3fr repeat(3,.6fr);gap:26px}
}
@media(max-width:820px){.site-header{padding:10px 14px 0}
.nav-shell{height:60px;padding-left:13px}
.nav-links{display:none}
.nav-actions{margin-left:auto}
.mobile-links{display:flex}
.hero h1{font-size:clamp(3.15rem,8.4vw,4.2rem)}
.models-shell{padding:34px}
.footer-main{grid-template-columns:1.4fr repeat(3,.7fr);gap:20px}
}
@media(max-width:640px){.c-page [id]{scroll-margin-top:104px}
.container{width:calc(100% - 32px)}
.section{padding:64px 0}
.hero{padding:38px 0 24px}
.hero-copy{padding-top:18px}
.hero h1{margin-top:20px;font-size:clamp(2.55rem,10.5vw,3.25rem)}
.hero-subtitle{margin-top:20px;font-size:14.5px}
.hero-actions{margin-top:26px}
.hero-actions .btn{flex:1 1 180px}
.hero-points{gap:9px 16px;margin-top:21px;font-size:11px}
.gateway-stage{width:min(108%,440px)}
.gateway-core{width:154px;height:154px}
.core-disc{width:143px;height:143px}
.core-logo{width:42px;height:42px}
.model-badge{min-width:118px;gap:8px;padding:8px 10px}
.model-icon{width:28px;height:28px}
.badge-claude{left:0}
.badge-gpt{right:0}
.badge-gemini{left:2%}
.chip-api{display:none}
.visual-caption{margin-top:-8px}
.section-head{margin-bottom:30px}
.section-head h2{font-size:clamp(2rem,8.5vw,2.55rem)}
.capabilities,.models,.quickstart{padding-top:54px}
.bento-grid{gap:14px}
.bento-card,.bento-card:not(.span-7):not(.span-5),.bento-card:last-child{grid-column:span 12;padding:23px;border-radius:24px}
.bento-card h3,.bento-card:first-child h3,.bento-card:nth-child(2) h3{font-size:21px}
.flow-row{grid-template-columns:1fr 26px 1.15fr}
.flow-row>.flow-arrow:nth-of-type(2){display:none}
.flow-models{grid-column:1/-1;flex-direction:row;margin-top:12px;padding-top:11px;border-top:1px solid var(--line)}
.flow-model{flex:1;justify-content:center}
.metrics{gap:24px}
.models-shell{padding:27px 20px;border-radius:28px}
.models-intro h2{font-size:2.15rem}
.model-panel{padding:13px}
.model-row{grid-template-columns:40px 1fr;gap:11px;padding:14px 5px}
.model-logo{width:40px;height:40px}
.model-tags{grid-column:2;justify-content:flex-start;max-width:none}
.quickstart-grid{margin-top:32px}
.steps{grid-template-columns:1fr;gap:0}
.step{grid-template-columns:44px 1fr;gap:16px;padding-bottom:26px}
.step:not(:last-child)::after{display:block;top:46px;bottom:4px;left:21px}
.step-number{width:44px;height:44px}
.code-window{border-radius:22px}
.code-head{padding:13px 16px}
.code-body{padding:19px 17px}
.code-body pre{font-size:11px}
.code-foot{padding:0 17px 16px}
.status-items{width:100%;flex-direction:column;gap:5px}
.final-section{padding:48px 0 64px}
.final-card{padding:56px 21px 48px;border-radius:30px}
.final-card h2{font-size:clamp(2.15rem,9.5vw,2.85rem)}
.final-actions .btn{flex:1 1 190px}
.footer-main{grid-template-columns:repeat(3,1fr);gap:18px;padding-top:38px}
.footer-brand{grid-column:1/-1;margin-bottom:8px}
.footer-bottom{flex-direction:column;gap:7px}
.footer-bottom p:last-child{text-align:left}
}
@media(max-width:430px){.brand-copy small{display:none}
.nav-shell{padding-right:7px}
.nav-actions{gap:5px}
.btn-sm{padding-inline:12px}
.hero h1{font-size:2.5rem}
.title-spark{right:-27px;width:24px;height:24px}
.eyebrow span{display:none}
.gateway-stage{width:108%}
.model-badge{min-width:111px;padding:8px}
.model-badge small{display:none}
.core-disc{width:136px;height:136px}
.quota-ring{width:92px;height:92px}
.status-bar{gap:12px;padding:16px}
}
@media(prefers-reduced-motion:reduce){html{scroll-behavior:auto}
*,*::before,*::after{animation:none!important;transition:none!important;scroll-behavior:auto!important}
}

.c-page {
  color-scheme: light;
}

/* Locale switcher: scoped to the Aurora landing only. */
.c-locale :deep(.relative > button) {
  min-height: 36px;
  padding: 7px 9px;
  color: #625a72;
  border-radius: 11px;
  transition: color 180ms ease, background-color 180ms ease, box-shadow 180ms ease;
}

.c-locale :deep(.relative > button:hover) {
  color: #6d49df;
  background: rgba(255, 255, 255, 0.82);
  box-shadow: inset 0 0 0 1px rgba(121, 87, 232, 0.13);
}

.c-locale :deep(.relative > button svg) {
  color: #9a8bb5;
}

.c-locale :deep(.absolute.right-0) {
  padding: 4px;
  border-color: rgba(121, 87, 232, 0.18);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.94);
  box-shadow: 0 20px 48px -22px rgba(62, 48, 112, 0.38), inset 0 1px 0 #fff;
  backdrop-filter: blur(18px) saturate(150%);
}

.c-locale :deep(.absolute.right-0 button) {
  min-height: 36px;
  color: #565069;
  border-radius: 10px;
}

.c-locale :deep(.absolute.right-0 button:hover) {
  color: #6d49df;
  background: #f3effb;
}

.c-locale :deep(.absolute.right-0 button.bg-primary-50) {
  color: #6d49df;
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.13), rgba(86, 143, 232, 0.08));
}

.c-locale :deep(.absolute.right-0 button.bg-primary-50:hover) {
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.18), rgba(86, 143, 232, 0.11));
}

.c-locale :deep(.absolute.right-0 svg.text-primary-500) {
  color: #7957e8;
}
</style>
