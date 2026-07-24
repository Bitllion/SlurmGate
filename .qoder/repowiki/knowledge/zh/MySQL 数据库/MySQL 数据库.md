---
kind: external_dependency
name: MySQL 数据库
slug: mysql
category: external_dependency
category_hints:
    - vendor_identity
    - auth_protocol
scope:
    - '**'
---

### MySQL 数据库
- **角色**：持久化存储用户、审计日志、资源历史、作业模板等业务数据
- **集成点**：GORM + `gorm.io/driver/mysql` 驱动连接；连接参数在 `server/config/config.yaml` 的 `database.*` 段配置（host/port/user/password/database）
- **认证协议**：使用用户名+密码明文配置注入，字符集 utf8mb4
- **注意**：生产环境需将配置文件中的密码从源码中移出，改用环境变量或密钥管理