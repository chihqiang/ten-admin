<script setup lang="ts">
/** 官网首页：产品介绍、能力、架构和技术栈。 */
import {
  Activity,
  ArrowRight,
  Blocks,
  CalendarCheck,
  Check,
  Code2,
  CreditCard,
  Database,
  Fingerprint,
  GitBranch,
  Globe2,
  KeyRound,
  LockKeyhole,
  PanelsTopLeft,
  Server,
  ShieldCheck,
  Sparkles,
  Terminal,
} from "@lucide/vue";

import SiteHeader from "@/components/layout/SiteHeader.vue";
import SiteFooter from "@/components/layout/SiteFooter.vue";

/** 首页展示的核心能力。 */
const capabilities = [
  { icon: Blocks, title: "模块化内核", text: "核心能力按 model / logic / handler 分层，业务模块独立组织，权限、菜单和任务按模块接入。" },
  { icon: ShieldCheck, title: "RBAC 权限", text: "角色、菜单、部门、数据范围一体。按钮级权限码贯穿后端路由和前端渲染。" },
  { icon: KeyRound, title: "OAuth 2.0 / OIDC", text: "内置授权码 + PKCE、授权确认、客户端管理、令牌轮换与吊销，可作为统一身份提供方接入第三方应用。" },
  { icon: Fingerprint, title: "Passkey 与登录安全", text: "支持 Passkey 无密码登录，配合登录锁定、限流、图形验证码、密码策略与会话管理保障账号安全。" },
  { icon: PanelsTopLeft, title: "协议化 UI", text: "TenUI 用页面协议描述列表、表单、树和操作，后台页面不必重复手写。" },
  { icon: CreditCard, title: "通用支付", text: "支付意图、支付 token、余额支付、交易流水与退款记录一体，内置支付密钥与令牌重放保护。" },
  { icon: CalendarCheck, title: "会员与签到", text: "C 端会员资料、登录设备、收货地址与资产流水，以及每日签到、连续天数和积分奖励。" },
  { icon: Database, title: "多数据库", text: "SQLite / MySQL / PostgreSQL 统一迁移与初始化，可选 Redis 支撑缓存、限流与分布式锁。" },
  { icon: Activity, title: "任务调度与可观测", text: "cron 任务、手动执行与执行历史，配合登录日志、操作日志、在线会话和请求 ID，问题可追踪。" },
];

/** 首页技术栈。 */
const stack = [
  { name: "Go", desc: "后端、OAuth 2.0 / OIDC" },
  { name: "Next.js", desc: "管理后台" },
  { name: "Vue 3", desc: "官网与用户中心" },
  { name: "Tailwind CSS", desc: "统一设计语言" },
  { name: "GORM", desc: "SQLite / MySQL / PostgreSQL" },
  { name: "Redis", desc: "会话、缓存与分布式锁" },
  { name: "Passkey", desc: "WebAuthn 无密码登录" },
  { name: "ten-go", desc: "HTTP、校验与基础组件" },
];

/** 接入步骤。 */
const steps = [
  { step: "01", title: "启动基础设施", text: "认证、权限、菜单、部门、OAuth 2.0、支付、签到、审计、任务、附件与存储一次装配。" },
  { step: "02", title: "按需扩展模块", text: "在核心账号、权限、审计和任务能力之上增加业务模块。" },
  { step: "03", title: "专注业务本身", text: "后台页面、用户端、定时任务都复用同一套后端能力。" },
];
</script>

<template>
  <div class="min-h-screen bg-white">
    <SiteHeader />

    <main>
      <!-- Hero -->
      <section class="relative overflow-hidden bg-[#f6f9ff] pt-16 text-ink-900">
        <div class="light-grid absolute inset-0" />
        <div class="tech-scanline" />
        <div class="absolute -top-40 left-1/2 h-[520px] w-[820px] -translate-x-1/2 rounded-full bg-brand-400/15 blur-[120px]" />
        <div class="absolute top-24 left-[8%] hidden font-mono text-[10px] tracking-[0.2em] text-ink-300 lg:block">39.9042° N / 116.4074° E</div>
        <div class="absolute top-24 right-[8%] hidden font-mono text-[10px] tracking-[0.2em] text-ink-300 lg:block">SYS.STATUS: <span class="text-mint-500">ONLINE</span></div>
        <div class="absolute right-0 bottom-0 h-[360px] w-[360px] rounded-full bg-mint-500/10 blur-[100px]" />

        <div class="container-page relative py-20 sm:py-28 lg:py-32">
          <div class="mx-auto max-w-4xl text-center">
            <div class="tech-label mb-5 text-ink-300">/ build the foundation /</div>
            <div class="badge mx-auto border-ink-200 bg-white text-ink-600 shadow-sm">
              <span class="size-1.5 rounded-full bg-mint-400" />
              OAuth 2.0 · Passkey · 支付 · 会员
            </div>
            <h1 class="mt-7 text-5xl leading-[1.08] font-bold tracking-[-0.045em] sm:text-6xl lg:text-7xl">
              把后台基础设施
              <span class="block bg-gradient-to-r from-ink-900 via-ink-900 to-brand-600 bg-clip-text text-transparent">做成可复用的产品</span>
            </h1>
            <p class="mx-auto mt-6 max-w-2xl text-base leading-8 text-ink-500 sm:text-lg">
              Go 编写，模块驱动。认证与 RBAC、OAuth 2.0 / OIDC、Passkey、协议化 UI、审计、任务、支付与会员体系已经就位，
              让你从第一天就专注于真正重要的业务。
            </p>
            <div class="mt-9 flex flex-col items-center justify-center gap-3 sm:flex-row">
              <RouterLink to="/login" class="btn-brand px-6 py-3 text-sm">
                进入用户中心
                <ArrowRight class="size-4" />
              </RouterLink>
              <a href="#features" class="btn-outline px-6 py-3">
                看看能做什么
              </a>
            </div>
            <div class="mt-10 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-xs text-ink-400">
              <span class="inline-flex items-center gap-1.5"><Check class="size-3.5 text-brand-500" /> 单仓库交付</span>
              <span class="inline-flex items-center gap-1.5"><Check class="size-3.5 text-brand-500" /> 模块化扩展</span>
              <span class="inline-flex items-center gap-1.5"><Check class="size-3.5 text-brand-500" /> OAuth 2.0 与 Passkey</span>
              <span class="inline-flex items-center gap-1.5"><Check class="size-3.5 text-brand-500" /> 多数据库支持</span>
            </div>
          </div>

          <!-- Console preview -->
          <div class="relative mx-auto mt-16 max-w-5xl">
            <div class="overflow-hidden rounded-2xl border border-ink-200/70 bg-white/70 p-2 shadow-2xl shadow-ink-950/10 backdrop-blur">
              <div class="overflow-hidden rounded-xl border border-ink-100 bg-white text-ink-900 shadow-inner shadow-ink-950/[0.02]">
                <div class="flex items-center gap-2 border-b border-ink-100 px-4 py-3">
                  <span class="size-2.5 rounded-full bg-red-400/70" />
                  <span class="size-2.5 rounded-full bg-amber-400/70" />
                  <span class="size-2.5 rounded-full bg-mint-400/70" />
                  <span class="ml-2 font-mono text-[10px] text-ink-400">ten-admin / dashboard</span>
                  <span class="ml-auto hidden items-center gap-1.5 rounded-md bg-ink-50 px-2 py-1 text-[10px] text-ink-400 sm:inline-flex">
                    <Terminal class="size-3" /> go run .
                  </span>
                </div>
                <div class="grid gap-0 sm:grid-cols-[180px_1fr]">
                  <div class="hidden border-r border-ink-100 p-4 sm:block">
                    <div class="mb-4 text-[10px] font-semibold tracking-widest text-ink-300">WORKSPACE</div>
                    <div class="space-y-1 text-xs text-ink-500">
                      <div class="rounded-lg bg-brand-50 px-3 py-2 font-medium text-brand-600">仪表盘</div>
                      <div class="px-3 py-2">账号管理</div>
                      <div class="px-3 py-2">角色权限</div>
                      <div class="px-3 py-2">开放平台</div>
                      <div class="px-3 py-2">支付订单</div>
                      <div class="px-3 py-2">会员签到</div>
                      <div class="px-3 py-2">定时任务</div>
                    </div>
                  </div>
                  <div class="p-4 sm:p-6">
                    <div class="mb-4 flex items-center justify-between">
                      <div>
                        <div class="text-xs text-ink-400">今日概览</div>
                        <div class="mt-1 text-lg font-semibold">系统运行正常</div>
                      </div>
                      <span class="rounded-full border border-mint-400/20 bg-mint-400/10 px-2.5 py-1 text-[10px] text-mint-300">Live</span>
                    </div>
                    <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
                      <div v-for="item in [{ label: '账号', value: '1,284' }, { label: '在线会话', value: '326' }, { label: '支付订单', value: '86' }, { label: '定时任务', value: '12' }]" :key="item.label" class="rounded-lg border border-ink-100 bg-ink-50/60 p-3">
                        <div class="text-[10px] text-ink-400">{{ item.label }}</div>
                        <div class="mt-1 text-lg font-semibold">{{ item.value }}</div>
                      </div>
                    </div>
                    <div class="mt-4 rounded-lg border border-ink-100 bg-ink-50/40 p-4">
                      <div class="mb-4 flex items-center justify-between text-[10px] text-ink-400">
                        <span>近 7 天请求量</span><span>+18.4%</span>
                      </div>
                      <div class="flex h-20 items-end gap-1.5">
                        <div v-for="height in [28, 42, 35, 58, 46, 72, 64]" :key="height" class="flex-1 rounded-t-sm bg-gradient-to-t from-brand-600 to-brand-400" :style="{ height: `${height}%` }" />
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Features -->
      <section id="features" class="bg-ink-50/60 py-24 sm:py-32">
        <div class="container-page">
          <div class="max-w-2xl">
            <div class="section-kicker"><Sparkles class="size-3.5" /> 内置能力</div>
            <h2 class="text-3xl font-bold tracking-tight text-ink-900 sm:text-4xl">少写脚手架，多写业务</h2>
            <p class="mt-4 text-base leading-8 text-ink-500">
              这些能力不是示例，而是已经跑在后台里的基础设施。每一个都可以按需启用、组合和替换。
            </p>
          </div>
          <div class="mt-12 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            <article v-for="(item, index) in capabilities" :key="item.title" class="card tech-corners group relative overflow-hidden p-6 transition duration-300 hover:-translate-y-1 hover:border-brand-200">
              <div class="absolute top-4 right-4 font-mono text-[10px] text-ink-300">0{{ index + 1 }}</div>
              <div class="grid size-11 place-items-center rounded-xl bg-brand-50 text-brand-600 transition group-hover:bg-brand-600 group-hover:text-white">
                <component :is="item.icon" class="size-5" />
              </div>
              <h3 class="mt-5 text-base font-semibold">{{ item.title }}</h3>
              <p class="mt-2 text-sm leading-7 text-ink-500">{{ item.text }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- Architecture -->
      <section id="architecture" class="py-24 sm:py-32">
        <div class="container-page grid gap-14 lg:grid-cols-[0.9fr_1.1fr] lg:items-center">
          <div>
            <div class="section-kicker"><GitBranch class="size-3.5" /> 架构</div>
            <h2 class="text-3xl font-bold tracking-tight text-ink-900 sm:text-4xl">边界清晰，才能长期维护</h2>
            <p class="mt-4 text-base leading-8 text-ink-500">
              从入口到业务模块，每一层只做一件事。认证、OAuth 2.0、支付与会员能力各司其职，新增业务是新增模块，而不是继续往核心文件里堆代码。
            </p>
            <div class="mt-8 space-y-4">
              <div v-for="item in steps" :key="item.step" class="flex gap-4">
                <div class="mt-0.5 font-mono text-xs font-semibold text-brand-600">{{ item.step }}</div>
                <div>
                  <div class="text-sm font-semibold text-ink-900">{{ item.title }}</div>
                  <p class="mt-1 text-sm leading-6 text-ink-500">{{ item.text }}</p>
                </div>
              </div>
            </div>
          </div>
          <div class="relative overflow-hidden rounded-2xl border border-ink-100 bg-gradient-to-br from-white via-[#f6f9ff] to-[#eaf2ff] p-5 shadow-xl shadow-brand-500/5 sm:p-7">
            <div class="light-grid pointer-events-none absolute inset-0 opacity-60" />
            <div class="relative mb-5 flex items-center gap-2 font-mono text-[10px] font-semibold tracking-widest text-ink-400 uppercase">
              <Code2 class="size-3.5" /> request lifecycle
            </div>
            <div class="space-y-2 font-mono text-xs leading-6">
              <div v-for="(line, index) in [
                'main.go           启动装配',
                '  ├─ svc          服务上下文',
                '  ├─ route        HTTP 路由',
                '  └─ task         定时任务',
                '',
                'logic/            业务逻辑',
                '  ├─ admin        后台管理',
                '  ├─ common       OAuth 2.0 / OIDC',
                '  └─ user         会员与个人中心',
                '',
                'core/             内核能力',
                '  ├─ tenui        协议化 UI',
                '  ├─ oidc         OIDC 签名器',
                '  └─ repository   数据访问',
              ]" :key="index" :class="['rounded px-3 py-1', line.includes('main.go') ? 'bg-brand-50 text-brand-600' : line.startsWith('core') || line.startsWith('logic') ? 'text-ink-700' : 'text-ink-500']">
                {{ line || " " }}
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Stack -->
      <section id="stack" class="border-y border-ink-100 bg-white py-24 sm:py-32">
        <div class="container-page">
          <div class="flex flex-col justify-between gap-6 md:flex-row md:items-end">
            <div class="max-w-xl">
              <div class="section-kicker"><Server class="size-3.5" /> 技术栈</div>
              <h2 class="text-3xl font-bold tracking-tight text-ink-900 sm:text-4xl">熟悉的技术，可靠的组合</h2>
              <p class="mt-4 text-base leading-8 text-ink-500">不追求新潮，只选择能长期维护、团队容易上手的工具。</p>
            </div>
            <div class="flex items-center gap-2 text-sm text-ink-500"><Globe2 class="size-4" /> 单仓库 · 多端</div>
          </div>
          <div class="mt-10 grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div v-for="item in stack" :key="item.name" class="rounded-xl border border-ink-100 bg-ink-50/50 p-4 transition hover:border-brand-200 hover:bg-white">
              <div class="text-sm font-semibold text-ink-900">{{ item.name }}</div>
              <div class="mt-1 text-xs text-ink-500">{{ item.desc }}</div>
            </div>
          </div>
        </div>
      </section>

      <!-- CTA -->
      <section class="bg-[#f6f9ff] py-24">
        <div class="container-page relative overflow-hidden rounded-3xl border border-ink-100 bg-gradient-to-br from-brand-50 via-white to-ink-50 px-6 py-16 text-center shadow-[0_20px_60px_-30px_rgb(37_99_235/0.35)] sm:px-16">
          <div class="absolute -top-20 left-1/2 h-64 w-64 -translate-x-1/2 rounded-full bg-brand-400/20 blur-3xl" />
          <div class="relative">
            <div class="mx-auto grid size-12 place-items-center rounded-2xl bg-brand-600 text-ink-900"><LockKeyhole class="size-5" /></div>
            <h2 class="mt-6 text-3xl font-bold tracking-tight sm:text-4xl">从登录开始，体验完整用户体系</h2>
            <p class="mx-auto mt-4 max-w-xl text-sm leading-7 text-ink-500">个人资料、Passkey 与登录设备、收货地址、每日签到和账户资产都在用户中心里。</p>
            <div class="mt-8 flex justify-center gap-3">
              <RouterLink to="/login" class="btn-brand px-6 py-3">立即登录 <ArrowRight class="size-4" /></RouterLink>
              <RouterLink to="/register" class="btn-outline px-6 py-3">注册账号</RouterLink>
            </div>
          </div>
        </div>
      </section>
    </main>

    <SiteFooter />
  </div>
</template>
