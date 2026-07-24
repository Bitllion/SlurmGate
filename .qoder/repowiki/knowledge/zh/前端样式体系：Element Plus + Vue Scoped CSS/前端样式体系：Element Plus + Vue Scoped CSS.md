---
kind: frontend_style
name: 前端样式体系：Element Plus + Vue Scoped CSS
category: frontend_style
scope:
    - '**'
source_files:
    - web/src/main.ts
    - web/src/App.vue
    - web/src/layouts/MainLayout.vue
    - web/src/views/Dashboard.vue
    - web/package.json
---

本项目的 UI 样式基于 Element Plus 组件库与 Vue 3 的 scoped CSS 构建，未引入独立的 CSS 框架（如 Tailwind、Ant Design Vue）或预处理器（SCSS/Less），整体风格简洁、以深色侧边栏+浅色内容区的后台管理布局为主。

1. 使用的系统与工具
- 组件库：Element Plus（v2.14.3），在 `web/src/main.ts` 中全局注册并配置中文语言包 `zhCn`，同时批量注册 `@element-plus/icons-vue` 图标。
- 构建与运行：Vite 8.x，Vue 3.5 单文件组件（SFC）模式，TypeScript 支持。
- 图表与终端：ECharts 6 用于 Dashboard 数据可视化，xterm 5 配合 @codemirror/theme-one-dark 提供代码编辑与终端体验。

2. 关键文件与位置
- `web/src/main.ts`：应用入口，统一引入 Element Plus 主题 CSS（`element-plus/dist/index.css`）、Pinia、Router 并挂载。
- `web/src/App.vue`：全局基础样式重置（box-sizing、字体族、高度 100%），作为根容器。
- `web/src/layouts/MainLayout.vue`：主布局组件，使用 Element Plus 的 `<el-container>` 系列搭建侧边栏+顶栏+主内容区，并通过 `<style scoped>` 定义侧边栏背景色（#304156）、顶栏白色背景等。
- `web/src/views/Dashboard.vue` 及各业务视图：通过 `<style scoped>` 局部覆盖卡片、表格、统计数字等样式。

3. 架构与约定
- 样式组织：采用 Vue SFC 的 `<style scoped>` 模式，每个组件独立维护自身样式，避免全局污染；仅在 `App.vue` 中放置全局 reset 样式。
- 主题策略：直接依赖 Element Plus 默认主题，通过组件属性（如 `background-color`、`text-color`、`active-text-color`、`type="danger/success/warning"`）控制颜色，未自定义主题变量或覆盖全局 CSS。
- 响应式：主要依赖 Element Plus 的栅格系统（`<el-row>`、`<el-col :span=...>`）进行布局，未见媒体查询或移动端适配逻辑。
- 图标与语言：所有图标来自 `@element-plus/icons-vue`，界面文案统一使用中文。

4. 约定与约束
- 组件样式必须写在各自 `.vue` 文件的 `<style scoped>` 块内，禁止在组件内引入外部 CSS 文件。
- 全局样式仅允许在 `App.vue` 中进行基础 reset（字体、盒模型、高度），不得在此处定义业务样式。
- 颜色与主题通过 Element Plus 组件属性传递（如 `type="danger"`、`background-color="#304156"`），不直接编写自定义 CSS 变量或覆盖 Element 默认样式。
- 布局结构遵循 `MainLayout.vue` 的 `<el-container>` → `<el-aside>` + `<el-header>` + `<el-main>` 模式，新页面应嵌套于该布局之下。