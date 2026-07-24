---
kind: external_dependency
name: ECharts 图表库
slug: echarts
category: external_dependency
category_hints:
    - framework_behavior
scope:
    - '**'
---

### ECharts 图表库
- **角色**：渲染集群资源趋势图（CPU/内存利用率折线图、作业吞吐量柱状图等）
- **集成点**：`web/src/views/Dashboard.vue` 中通过 Vue 组件实例化 ECharts 实例，监听后端 `/dashboard/trends` 接口定时刷新数据
- **行为约定**：图表需在窗口 resize 时重新计算尺寸，避免布局错乱