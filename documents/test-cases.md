# CloudSX 测试用例

> 基于测试计划（documents/test-plan.md）编写的详细测试用例，共18个模块。

---


## 模块1: 用户认证模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-01-01 | 正确账号密码登录返回JWT和refreshToken | 系统已初始化，存在管理员账号 | POST /api/user/login，body含正确username和password | 返回200，包含token(JWT)和refreshToken | P0 |
| TC-01-02 | 错误密码登录返回提示 | 存在管理员账号 | POST /api/user/login，password为错误值 | 返回401，提示用户名或密码错误，不返回token | P0 |
| TC-01-03 | 不存在的用户名登录 | 系统已初始化 | POST /api/user/login，username为不存在的值 | 返回401，提示用户名或密码错误 | P0 |
| TC-01-04 | 连续5次错误密码锁定15分钟 | 存在账号testuser | 连续5次发送错误密码登录；第6次使用正确密码 | 第5次后返回锁定提示；第6次正确密码仍被拒 | P0 |
| TC-01-05 | 锁定期间正确密码无法登录 | 账号已因5次错误被锁定 | POST /api/user/login，使用正确密码 | 返回锁定提示，无法获取token | P0 |
| TC-01-06 | 锁定超时后可正常登录 | 账号已锁定，等待15分钟 | 等待15分钟后用正确密码登录 | 返回200，成功获取token和refreshToken | P1 |
| TC-01-07 | 登录成功记录LastLoginAt和LastLoginIP | 存在有效账号 | 登录成功后查询用户信息 | LastLoginAt更新为当前时间，LastLoginIP为请求IP | P0 |
| TC-01-08 | 登录失败不更新LastLoginAt和LastLoginIP | 存在有效账号 | 使用错误密码登录后查询字段 | LastLoginAt和LastLoginIP保持不变 | P1 |
| TC-01-09 | 有效refreshToken获取新JWT | 已登录持有refreshToken | POST /api/user/refresh | 返回200，包含新JWT token | P0 |
| TC-01-10 | 过期refreshToken刷新失败 | refreshToken已过期 | POST /api/user/refresh使用过期token | 返回401，提示token已过期 | P0 |
| TC-01-11 | 无效refreshToken刷新失败 | 使用随机字符串 | POST /api/user/refresh使用无效token | 返回401，提示token无效 | P0 |
| TC-01-12 | 刷新后旧refreshToken失效(轮转) | 已登录持有refreshToken | 第一次refresh成功后用旧token再次refresh | 第二次返回401，旧token已失效 | P0 |
| TC-01-13 | 登出后JWT加入黑名单 | 已登录持有JWT | POST /api/user/logout后用同JWT访问受保护接口 | 登出成功；旧JWT访问返回401 | P0 |
| TC-01-14 | 未登录直接访问受保护接口 | 无JWT | 不携带Authorization访问GET /api/user/info | 返回401 | P0 |
| TC-01-15 | 无效JWT格式访问受保护接口 | 格式错误的JWT | GET /api/user/info携带无效JWT | 返回401，提示token无效 | P0 |
| TC-01-16 | 黑名单过期自动清理 | 已登出JWT在黑名单 | 等待JWT过期后检查内存黑名单 | 过期记录被自动清理 | P2 |
| TC-01-17 | 服务重启后黑名单清空 | 已登出用户 | 重启服务后用旧JWT访问 | 黑名单丢失，未过期JWT仍可用 | P1 |
| TC-01-18 | 管理员创建新用户 | 管理员已登录 | POST /api/user/create | 返回200，新用户创建成功 | P0 |
| TC-01-19 | 非管理员无法创建用户 | 普通用户已登录 | POST /api/user/create | 返回403，权限不足 | P0 |
| TC-01-20 | 管理员修改用户信息 | 管理员已登录，存在目标用户 | PUT /api/user/update | 返回200，用户信息更新成功 | P0 |
| TC-01-21 | 管理员删除用户 | 管理员已登录，存在目标用户 | DELETE /api/user/delete | 返回200，用户删除成功 | P0 |
| TC-01-22 | 管理员删除自己 | 管理员已登录 | DELETE删除自己的ID | 返回错误，不允许删除自己 | P1 |
| TC-01-23 | 修改密码-旧密码正确 | 已登录用户 | PUT /api/user/password，旧密码正确 | 返回200，新密码可登录 | P0 |
| TC-01-24 | 修改密码-旧密码错误 | 已登录用户 | PUT /api/user/password，旧密码错误 | 返回错误，密码未修改 | P0 |
| TC-01-25 | 密码强度校验-少于6位 | 已登录用户 | 新密码设为5位 | 返回错误，长度不足6位 | P0 |
| TC-01-26 | 密码强度校验-恰好6位 | 已登录用户 | 新密码设为6位 | 返回200，修改成功 | P1 |
| TC-01-27 | 创建用户密码少于6位 | 管理员已登录 | POST /api/user/create，密码5位 | 返回错误，长度不足 | P0 |
| TC-01-28 | 用户列表分页搜索 | 管理员已登录，存在多用户 | GET /api/user/list?page=1&page_size=10&keyword=admin | 返回分页列表和搜索结果 | P0 |
| TC-01-29 | 用户列表分页超出范围 | 管理员已登录 | GET /api/user/list?page=999 | 返回空列表，总数正确 | P2 |
| TC-01-30 | 登录请求参数缺失 | 无 | POST /api/user/login缺少password | 返回400，参数不完整 | P1 |


---

## 模块2: 系统监控模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-02-01 | 获取最新监控数据-正常返回 | 服务已运行，后台采集至少2次 | GET /api/monitor/current | 返回200，包含CPU/内存/磁盘/网络等完整指标 | P0 |
| TC-02-02 | 获取最新监控-首次采集 | 服务刚启动 | GET /api/monitor/current | 返回latest快照 | P1 |
| TC-02-03 | 获取最新监控-未采集 | 尚未执行采集 | GET /api/monitor/current | 返回200，空JSON | P1 |
| TC-02-04 | 历史查询-默认24小时 | 缓冲区有数据 | GET /api/monitor/list | 返回200，默认最近24小时 | P0 |
| TC-02-05 | 历史查询-指定时间范围 | 缓冲区有数据 | GET /api/monitor/list?start_time=&end_time= | 返回200，指定范围数据 | P0 |
| TC-02-06 | 历史查询-start格式错误 | 已登录 | start_time格式错误 | 返回400 | P0 |
| TC-02-07 | 历史查询-end格式错误 | 已登录 | end_time格式错误 | 返回400 | P0 |
| TC-02-08 | 历史查询-start为未来时间 | 已登录 | start_time为未来 | 返回400 | P1 |
| TC-02-09 | 历史查询-start晚于end | 已登录 | start晚于end | 返回400 | P0 |
| TC-02-10 | 历史查询-超过31天 | 已登录 | 时间跨度32天 | 返回400 | P0 |
| TC-02-11 | 历史查询-恰好31天 | 数据充足 | 跨度31天 | 返回200，按天聚合 | P1 |
| TC-02-12 | 12小时内不聚合 | 已登录 | 跨度6小时 | 原始5秒数据，降采样最多8640点 | P1 |
| TC-02-13 | 3天内按分钟聚合 | 已登录 | 跨度2天 | 按分钟聚合 | P1 |
| TC-02-14 | 30天内按小时聚合 | 已登录 | 跨度15天 | 按小时聚合 | P1 |
| TC-02-15 | 超出30天按天聚合 | 已登录 | 跨度31天 | 按天聚合 | P1 |
| TC-02-16 | 无数据返回空数组 | 已登录 | 无数据时间段 | 返回200，空数组 | P1 |
| TC-02-17 | 获取系统信息 | 已登录 | GET /api/monitor/system | 返回hostname/os/kernel/uptime | P0 |
| TC-02-18 | 系统信息30秒缓存 | 已登录 | 快速连续调用两次 | 两次返回相同uptime | P2 |
| TC-02-19 | Top进程-默认10个 | 已登录 | GET /api/monitor/processes | 最多10个，按CPU降序 | P0 |
| TC-02-20 | Top进程-指定数量 | 已登录 | n=5 | 最多5个 | P0 |
| TC-02-21 | Top进程-n超50 | 已登录 | n=100 | 最多50个 | P1 |
| TC-02-22 | Top进程-n无效 | 已登录 | n=abc | 默认10个 | P1 |
| TC-02-23 | Top进程-10秒缓存 | 已登录 | 10秒内调用两次 | 第二次返回缓存 | P2 |
| TC-02-24 | 获取告警配置 | 已登录 | GET alert_config | 默认阈值90 | P0 |
| TC-02-25 | 设置告警阈值-正常 | 已登录 | POST cpu_threshold=80 | 返回200 | P0 |
| TC-02-26 | 告警阈值-值为0 | 已登录 | cpu_threshold=0 | 返回400(1-100) | P0 |
| TC-02-27 | 告警阈值-值为101 | 已登录 | cpu_threshold=101 | 返回400(1-100) | P0 |
| TC-02-28 | 告警阈值-边界1 | 已登录 | cpu_threshold=1 | 返回200 | P1 |
| TC-02-29 | 告警阈值-边界100 | 已登录 | mem_threshold=100 | 返回200 | P1 |
| TC-02-30 | 告警阈值-空JSON | 已登录 | body为{} | 返回400 | P0 |
| TC-02-31 | 告警阈值-部分字段 | 已登录 | 仅cpu=80 | 返回200，仅CPU更新 | P1 |
| TC-02-32 | 告警触发-超阈值 | CPU阈值10%，实际超过 | 等待采集后查alerts | 返回告警记录 | P0 |
| TC-02-33 | 告警历史最多100条 | 超过100条告警 | GET alerts | 最多100条 | P1 |
| TC-02-34 | 导出CSV-正常 | 有历史数据 | GET export | 200，text/csv，BOM头 | P0 |
| TC-02-35 | 导出CSV-参数错误 | 已登录 | 时间格式错 | 返回400 | P0 |
| TC-02-36 | 导出CSV-无数据 | 无数据范围 | GET export | 200，仅表头 | P2 |
| TC-02-37 | 缓冲区30天容量 | 运行30天 | 查31天前数据 | 超过30天数据已覆盖 | P1 |
| TC-02-38 | 数据持久化恢复 | 有监控数据 | Save后重启Load | 数据一致 | P1 |
| TC-02-39 | 未登录访问 | 无JWT | GET current | 返回401 | P0 |
| TC-02-40 | 持久化文件损坏 | 损坏gzip | LoadFromFile | 返回错误，不崩溃 | P2 |


---

## 模块3: 文件管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-03-01 | 列出目录-正常 | 已登录 | GET /api/file?path=/tmp | 200，文件列表 | P0 |
| TC-03-02 | 列出目录-不存在 | 已登录 | path不存在 | 400 | P0 |
| TC-03-03 | 列出目录-传入文件 | 已登录 | path为文件 | 400，不是目录 | P0 |
| TC-03-04 | 路径穿越攻击 | 已登录 | path含../ | 400 | P0 |
| TC-03-05 | 获取根目录 | 已登录 | GET /api/file/root | Linux=/, Windows=C: | P0 |
| TC-03-06 | 磁盘使用-默认 | 已登录 | GET /api/file/disk | 根分区信息 | P0 |
| TC-03-07 | 磁盘使用-指定路径 | 已登录 | path=/home | /home分区信息 | P1 |
| TC-03-08 | 磁盘使用-无效路径 | 已登录 | path=../.. | 400 | P1 |
| TC-03-09 | 驱动器列表 | 已登录 | GET /api/file/drives | 磁盘/分区列表 | P0 |
| TC-03-10 | 上传-正常 | 已登录，目录可写 | POST /api/file | 200，上传成功 | P0 |
| TC-03-11 | 上传-超过100MB | 已登录 | >100MB | 400 | P0 |
| TC-03-12 | 上传-未指定目录 | 已登录 | 不传path | 400 | P0 |
| TC-03-13 | 上传-关键路径 | 已登录 | path为web/ | 400 | P0 |
| TC-03-14 | 上传-文件名含分隔符 | 已登录 | filename含/或\ | 拦截 | P0 |
| TC-03-15 | 下载-正常 | 已登录 | GET download?path=文件 | 200，octet-stream | P0 |
| TC-03-16 | 下载-不存在 | 已登录 | path不存在 | 400 | P0 |
| TC-03-17 | 下载-目录 | 已登录 | path为目录 | 400 | P0 |
| TC-03-18 | 下载-超过500MB | 已登录 | >500MB | 400 | P0 |
| TC-03-19 | 下载-关键路径 | 已登录 | config.json | 400 | P0 |
| TC-03-20 | 删除-正常 | 已登录 | DELETE /api/file | 200 | P0 |
| TC-03-21 | 删除-递归目录 | 已登录 | path为目录 | 200，递归删除 | P0 |
| TC-03-22 | 删除-关键路径保护 | 已登录 | config.json | 400 | P0 |
| TC-03-23 | 批量删除-正常 | 已登录 | paths<=100 | 200 | P0 |
| TC-03-24 | 批量删除-超100项 | 已登录 | paths>100 | 400 | P0 |
| TC-03-25 | 批量删除-部分失败 | 已登录 | 混合路径 | 207 | P1 |
| TC-03-26 | 重命名-正常 | 已登录 | PUT path+name | 200 | P0 |
| TC-03-27 | 重命名-名称含分隔符 | 已登录 | name含/或\ | 400 | P0 |
| TC-03-28 | 重命名-目标已存在 | 已登录 | name已存在 | 400 | P0 |
| TC-03-29 | 重命名-同名幂等 | 已登录 | name相同 | 200 | P2 |
| TC-03-30 | 创建目录-正常 | 已登录 | POST /api/file/dir | 200 | P0 |
| TC-03-31 | 创建目录-已存在 | 已登录 | 目录已存在 | 400 | P0 |
| TC-03-32 | 创建空文件-正常 | 已登录 | POST /api/file/file | 200，0字节 | P0 |
| TC-03-33 | 复制-正常 | 已登录 | POST copy，src+dst | 200 | P0 |
| TC-03-34 | 复制-源目标相同 | 已登录 | src=dst | 400 | P0 |
| TC-03-35 | 复制-目标存在无overwrite | 已登录 | 无overwrite | 409 | P0 |
| TC-03-36 | 复制-目标存在overwrite | 已登录 | overwrite=true | 200 | P0 |
| TC-03-37 | 复制到自身内部 | 已登录 | dst在src内 | 400 | P0 |
| TC-03-38 | 移动-正常 | 已登录 | PUT move，src+dst | 200 | P0 |
| TC-03-39 | 移动-源目标相同 | 已登录 | src=dst | 400 | P0 |
| TC-03-40 | 移动到自身内部 | 已登录 | dst在src内 | 400 | P0 |
| TC-03-41 | chmod-正常 | 已登录 | PUT chmod，mode=0644 | 200 | P0 |
| TC-03-42 | chmod-无效 | 已登录 | mode=999 | 400 | P0 |
| TC-03-43 | 读取文件内容-正常 | 已登录 | GET content，<10MB | 200 | P0 |
| TC-03-44 | 读取-二进制 | 已登录 | 二进制文件 | 400 | P0 |
| TC-03-45 | 读取-超10MB | 已登录 | >10MB | 400 | P0 |
| TC-03-46 | 读取-关键路径 | 已登录 | config.json | 400 | P0 |
| TC-03-47 | 保存-正常 | 已登录 | PUT content | 200 | P0 |
| TC-03-48 | 保存-目录 | 已登录 | path为目录 | 400 | P0 |
| TC-03-49 | 保存-文件不存在 | 已登录 | path不存在 | 400 | P0 |
| TC-03-50 | ZIP压缩-正常 | 已登录 | POST zip | 200 | P0 |
| TC-03-51 | ZIP压缩-源目标相同 | 已登录 | src=dst | 400 | P0 |
| TC-03-52 | ZIP解压-正常 | 已登录 | POST unzip | 200 | P0 |
| TC-03-53 | ZIP解压-受保护路径 | 已登录 | dst为web/ | 400 | P0 |
| TC-03-54 | 搜索文件-正常 | 已登录 | GET search | 200，匹配结果 | P0 |
| TC-03-55 | 搜索-缺少参数 | 已登录 | 无pattern | 400 | P0 |
| TC-03-56 | 文件大小-文件 | 已登录 | GET size | size+isDir=false | P0 |
| TC-03-57 | 文件大小-目录 | 已登录 | 目录 | 递归大小+isDir=true | P0 |
| TC-03-58 | 文件哈希-SHA256 | 已登录 | GET hash | hash值 | P0 |
| TC-03-59 | 路径存在-已存在 | 已登录 | GET exists | exists=true | P0 |
| TC-03-60 | 路径存在-不存在 | 已登录 | 不存在路径 | exists=false | P0 |
| TC-03-61 | 下载目录为ZIP-正常 | 已登录 | GET download-zip | 200，zip流 | P0 |
| TC-03-62 | 下载目录ZIP-超2GB | 已登录 | 超大目录 | 400 | P0 |
| TC-03-63 | 流式预览-正常 | 已登录 | GET stream | 200，自动Content-Type | P0 |
| TC-03-64 | 路径穿越防护 | 已登录 | path含../ | 400 | P0 |
| TC-03-65 | 未登录访问 | 无JWT | GET /api/file | 401 | P0 |

---

## 模块4: Docker 管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-04-01 | 拉取公开镜像 | Docker运行中 | POST pull | 200 | P0 |
| TC-04-02 | 拉取-未指定镜像 | Docker运行中 | body空 | 400 | P0 |
| TC-04-03 | 构建镜像 | 存在Dockerfile | POST build | 200 | P1 |
| TC-04-04 | 列出镜像 | Docker运行中 | GET image | 200 | P0 |
| TC-04-05 | 删除镜像 | 无容器引用 | DELETE image/{id} | 200 | P0 |
| TC-04-06 | 搜索镜像 | Docker运行中 | GET search | 200 | P1 |
| TC-04-07 | 创建容器-完整参数 | 已拉取镜像 | POST container | 200 | P0 |
| TC-04-08 | 创建容器-未指定镜像 | 已登录 | 无image | 400 | P0 |
| TC-04-09 | 创建容器-无效端口 | 已登录 | 端口非数字 | 400 | P1 |
| TC-04-10 | 列出容器 | Docker运行中 | GET container | 200 | P0 |
| TC-04-11 | 启动容器 | 已停止容器 | POST start/{id} | 200 | P0 |
| TC-04-12 | 停止容器 | 运行中容器 | POST stop/{id} | 200 | P0 |
| TC-04-13 | 重启容器 | 运行中容器 | POST restart/{id} | 200 | P0 |
| TC-04-14 | 删除容器 | 已停止容器 | DELETE container/{id} | 200 | P0 |
| TC-04-15 | 容器日志 | 运行中容器 | GET logs/{id} | 200 | P0 |
| TC-04-16 | 容器inspect | 存在容器 | GET container/{id} | 200 | P0 |
| TC-04-17 | 创建网络 | Docker运行中 | POST network | 200 | P0 |
| TC-04-18 | 创建存储卷 | Docker运行中 | POST volume | 200 | P0 |
| TC-04-19 | Docker不可用 | 停止Docker | 任意Docker API | 503 | P0 |
| TC-04-20 | 无效容器ID | Docker运行中 | 特殊字符ID | 400 | P1 |

---

## 模块5: 数据库管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-05-01 | 创建MySQL凭证 | 已登录 | POST /api/db | 200，密码脱敏*** | P0 |
| TC-05-02 | 创建PostgreSQL-含SSL | 已登录 | type=postgres | 200 | P0 |
| TC-05-03 | 创建SQLite凭证 | 已登录 | type=sqlite3 | 200 | P1 |
| TC-05-04 | 创建-不支持类型 | 已登录 | type=mongodb | 400 | P0 |
| TC-05-05 | 创建-名称重复 | 已存在同名 | 同名创建 | 409 | P0 |
| TC-05-06 | 创建-Host为空 | 已登录 | MySQL无Host | 400 | P1 |
| TC-05-07 | 创建-无效字符集 | 已登录 | charset=invalid | 400 | P1 |
| TC-05-08 | 创建-端口超范围 | 已登录 | port=70000 | 400 | P1 |
| TC-05-09 | 更新凭证 | 已存在凭证 | PUT /api/db/1 | 200 | P0 |
| TC-05-10 | 更新-密码***忽略 | 已存在凭证 | password=*** | 200不变 | P1 |
| TC-05-11 | 更新-名称重复 | 两个凭证 | 与另一同名 | 409 | P1 |
| TC-05-12 | 删除凭证 | 已存在凭证 | DELETE /api/db/1 | 200 | P0 |
| TC-05-13 | 凭证列表-分页 | 已存在凭证 | GET /api/db | 200 | P0 |
| TC-05-14 | 凭证详情 | 已存在凭证 | GET /api/db/1 | 200密码*** | P0 |
| TC-05-15 | 测试已保存凭证-成功 | MySQL运行 | POST test/1 | 200 | P0 |
| TC-05-16 | 测试已保存凭证-失败 | 密码错误 | POST test/2 | 500 | P0 |
| TC-05-17 | 测试未保存参数 | MySQL运行 | POST /api/db/test | 200 | P0 |
| TC-05-18 | MySQL备份 | mysqldump可用 | POST backup/1 | 200下载 | P0 |
| TC-05-19 | PostgreSQL备份 | pg_dump可用 | POST backup/3 | 200 | P0 |
| TC-05-20 | SQLite备份 | 已存在凭证 | POST backup/4 | 200 | P1 |
| TC-05-21 | 备份-凭证不存在 | 已登录 | POST backup/99999 | 404 | P1 |
| TC-05-22 | 备份-并发同凭证 | 已在备份 | 同时POST | 409 | P1 |
| TC-05-23 | 密码AES-256-GCM加密 | 创建含密码凭证 | 查数据库 | enc:前缀 | P0 |
| TC-05-24 | 批量删除凭证 | 已存在多个 | POST batch delete | 200 | P1 |
| TC-05-25 | 批量-超100条 | 已登录 | ids>100 | 400 | P2 |

---

## 模块6: FTP 管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-06-01 | 创建FTP用户-正常 | 已登录 | POST /api/ftp/user | 200 | P0 |
| TC-06-02 | 创建-用户名已存在 | 已存在同名 | 同名创建 | 409 | P0 |
| TC-06-03 | 创建-密码不足8位 | 已登录 | 密码<8位 | 400 | P1 |
| TC-06-04 | 创建-密码缺字母 | 已登录 | 纯数字 | 400 | P1 |
| TC-06-05 | 创建-密码缺数字 | 已登录 | 纯字母 | 400 | P1 |
| TC-06-06 | 创建-根目录为/ | 已登录 | root=/ | 400 | P1 |
| TC-06-07 | 创建-根目录非绝对路径 | 已登录 | relative | 400 | P1 |
| TC-06-08 | 删除FTP用户 | 已存在用户 | DELETE /api/ftp/{name} | 200 | P0 |
| TC-06-09 | 更新用户信息 | 已存在用户 | PUT update | 200 | P0 |
| TC-06-10 | 更新密码 | 已存在用户 | PUT password | 200 | P0 |
| TC-06-11 | 启用禁用用户 | 已存在用户 | PUT enabled | 200 | P0 |
| TC-06-12 | 设置带宽限制 | 已存在用户 | PUT max-rate | 200 | P1 |
| TC-06-13 | 带宽-负数 | 已存在用户 | max_rate=-1 | 400 | P1 |
| TC-06-14 | 批量删除 | 已存在多用户 | POST batch/delete | 200 | P0 |
| TC-06-15 | 批量-超100 | 已登录 | >100用户 | 400 | P1 |
| TC-06-16 | 批量启用禁用 | 已存在多用户 | POST batch/enabled | 200 | P1 |
| TC-06-17 | 批量设置权限 | 已存在多用户 | POST batch/permissions | 200 | P1 |
| TC-06-18 | 用户详情 | 已存在用户 | GET info/{name} | 200 | P0 |
| TC-06-19 | 用户列表-分页 | 已创建用户 | GET list | 200 | P0 |
| TC-06-20 | 检测FTP类型 | vsftpd运行 | GET server | 200 | P0 |
| TC-06-21 | 读取vsftpd配置 | vsftpd已安装 | GET config | 200 | P1 |
| TC-06-22 | 修改vsftpd配置 | 管理员权限 | PUT config | 200自动备份 | P1 |
| TC-06-23 | 修改配置-shell注入 | 管理员权限 | 含元字符 | 500 | P0 |
| TC-06-24 | 重启vsftpd | 管理员权限 | POST restart | 200 | P1 |
| TC-06-25 | 同步FTP用户 | 管理员权限 | PUT sync | 200 | P1 |
| TC-06-26 | 活跃连接 | 有FTP连接 | GET connections | 200 | P1 |
| TC-06-27 | 传输日志 | 存在日志 | GET logs | 200 | P1 |
| TC-06-28 | 日志统计 | 存在日志 | GET logs/stats | 200 | P1 |
| TC-06-29 | 磁盘使用量 | 已存在用户 | GET disk-usage | 200 | P1 |

---

## 模块7: 计划任务模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-07-01 | 添加任务-正常 | 已登录 | POST /api/crontab | 200 | P0 |
| TC-07-02 | 添加-快捷语法@daily | 已登录 | schedule=@daily | 200 | P1 |
| TC-07-03 | 添加-带超时 | 已登录 | timeout=60 | 200 | P1 |
| TC-07-04 | 添加-名称为空 | 已登录 | name空 | 400 | P1 |
| TC-07-05 | 添加-名称含非法字符 | 已登录 | 特殊字符 | 400 | P1 |
| TC-07-06 | 添加-名称超64字符 | 已登录 | name>64 | 400 | P1 |
| TC-07-07 | 添加-Cron格式错误 | 已登录 | 4段非5段 | 400 | P0 |
| TC-07-08 | 添加-Cron分钟越界 | 已登录 | 分钟=60 | 400 | P1 |
| TC-07-09 | 添加-Cron含换行 | 已登录 | schedule含换行 | 400 | P0 |
| TC-07-10 | 添加-命令为空 | 已登录 | command空 | 400 | P1 |
| TC-07-11 | 添加-命令含换行 | 已登录 | command含换行 | 400 | P0 |
| TC-07-12 | 添加-超时为负 | 已登录 | timeout=-10 | 400 | P2 |
| TC-07-13 | 更新任务 | 已存在任务 | PUT crontab/{name} | 200 | P0 |
| TC-07-14 | 删除任务 | 已存在任务 | DELETE crontab/{name} | 200 | P0 |
| TC-07-15 | 删除-不存在 | 已登录 | 不存在name | 500 | P1 |
| TC-07-16 | 列出任务 | crontab有任务 | GET /api/crontab | 200 | P0 |
| TC-07-17 | 列出-搜索 | 存在任务 | search=backup | 200 | P1 |
| TC-07-18 | 启用禁用任务 | 已存在任务 | POST toggle/{name} | 200 | P0 |
| TC-07-19 | 立即执行 | 已存在任务 | POST run/{name} | 200 | P0 |
| TC-07-20 | 执行-超时 | timeout=1,sleep10 | POST run | 200exit=-1 | P1 |
| TC-07-21 | 执行-不存在 | 已登录 | 不存在name | 500 | P1 |

---

## 模块8: 网站/Nginx 管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-08-01 | 添加网站-HTTP | Nginx已安装 | POST /api/web | 200vhost创建 | P0 |
| TC-08-02 | 添加网站-HTTPS | SSL证书有效 | https=true | 200含SSL块 | P0 |
| TC-08-03 | 添加-强制HTTPS跳转 | Nginx已安装 | ssl_force=true | 200return301 | P0 |
| TC-08-04 | 添加-域名已存在 | 已存在配置 | 同域名 | 409 | P0 |
| TC-08-05 | 添加-Nginx未安装 | 未安装 | POST /api/web | 503 | P0 |
| TC-08-06 | 添加-不支持类型 | 已登录 | type=apache | 400 | P1 |
| TC-08-07 | 添加-端口超范围 | Nginx已安装 | port=99999 | 400 | P1 |
| TC-08-08 | 添加-HTTPS缺证书 | 已登录 | https无证书 | 400 | P0 |
| TC-08-09 | 添加-域名格式非法 | Nginx已安装 | 非法domain | 400 | P1 |
| TC-08-10 | 添加-URL转发 | Nginx已安装 | 含url_proxy | 200 | P1 |
| TC-08-11 | 列出网站 | Nginx已安装 | GET list | 200 | P0 |
| TC-08-12 | 删除网站 | 已存在配置 | DELETE web/{name} | 200 | P0 |
| TC-08-13 | 删除-非法路径 | 已登录 | path=/etc/passwd | 400 | P0 |
| TC-08-14 | 更新网站 | 已存在配置 | PUT web/{name} | 200 | P0 |
| TC-08-15 | 网站详情 | 已存在配置 | GET info/{name} | 200 | P0 |
| TC-08-16 | Nginx状态-本地 | 本机安装 | GET nginx | available=true | P0 |
| TC-08-17 | Nginx状态-Docker | Docker容器 | GET nginx | isDocker=true | P0 |
| TC-08-18 | Nginx状态-未安装 | 未安装 | GET nginx | available=false | P0 |
| TC-08-19 | 更新-reload失败 | 配置错误 | PUT | 200+warning | P1 |

---

## 模块9: 防火墙/安全模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-09-01 | 防火墙状态-firewalld运行 | Linux+firewalld运行 | GET status | 200type=firewalld | P0 |
| TC-09-02 | 防火墙状态-firewalld未运行 | 已安装未运行 | GET status | running=false | P0 |
| TC-09-03 | 防火墙状态-未安装 | 无防火墙 | GET status | installed=false | P1 |
| TC-09-04 | 非Linux返回不可用 | Windows | GET status | available=false | P0 |
| TC-09-05 | 检测优先级-firewalld优先 | firewalld+ufw | GET status | type=firewalld | P0 |
| TC-09-06 | firewalld未运行不误判 | 已安装未运行 | GET status | type=firewalld非iptables | P0 |
| TC-09-07 | 启动防火墙-firewalld | 已安装未运行 | POST start | 200 | P0 |
| TC-09-08 | 启动防火墙-UFW | 仅UFW可用 | POST start | 200 | P1 |
| TC-09-09 | 停止防火墙 | 运行中 | POST stop | 200 | P0 |
| TC-09-10 | 非Linux启动防火墙 | Windows | POST start | 400 | P0 |
| TC-09-11 | 添加入站TCP规则 | 防火墙运行中 | POST /api/security | 200 | P0 |
| TC-09-12 | 添加出站UDP规则 | 防火墙运行中 | direction=outbound | 200 | P0 |
| TC-09-13 | 添加ICMP规则 | 防火墙运行中 | protocol=icmp | 200 | P1 |
| TC-09-14 | 添加带源IP规则 | 防火墙运行中 | 含source_ip | 200 | P1 |
| TC-09-15 | 添加DROP策略规则 | 防火墙运行中 | policy=drop | 200 | P1 |
| TC-09-16 | 添加规则-缺少必填 | 防火墙可用 | 缺protocol | 400 | P0 |
| TC-09-17 | 添加规则-无效端口 | 防火墙可用 | port=99999 | 400 | P1 |
| TC-09-18 | 添加IPv6规则 | 防火墙运行中 | version=ipv6 | 200 | P1 |
| TC-09-19 | 删除规则 | 已存在规则 | DELETE /api/security | 200 | P0 |
| TC-09-20 | 列出入站规则 | 有入站规则 | GET inbound | 200 | P0 |
| TC-09-21 | 列出出站规则 | 有出站规则 | GET outbound | 200 | P0 |
| TC-09-22 | 列出规则-未运行 | 未运行 | GET inbound | 200空数组 | P1 |
| TC-09-23 | 清空入站规则 | 有多条规则 | DELETE clear?inbound | 200 | P0 |
| TC-09-24 | 清空-缺少方向 | 无 | DELETE clear | 400 | P1 |
| TC-09-25 | 设置默认策略ACCEPT | 防火墙运行中 | PUT policy=accept | 200 | P0 |
| TC-09-26 | 设置默认策略DROP | 防火墙运行中 | PUT policy=drop | 200 | P0 |
| TC-09-27 | 未认证访问防火墙 | 无JWT | GET status | 401 | P0 |

---

## 模块10: 插件管理模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-10-01 | 获取插件列表 | 至少一个插件 | GET list | 200数组非空 | P0 |
| TC-10-02 | 插件列表含分类字段 | Docker插件 | GET list | 含category | P1 |
| TC-10-03 | 插件计数 | 已安装多个 | GET count | 200含num | P0 |
| TC-10-04 | 内置Docker插件-已安装 | Docker已安装 | GET list | installed=true | P0 |
| TC-10-05 | 内置Docker插件-未安装 | Docker未安装 | GET list | installed=false | P0 |
| TC-10-06 | URL安装-正常 | 有效插件URL | POST install | 200 | P0 |
| TC-10-07 | URL安装-缺少URL | 已登录 | 空body | 400 | P0 |
| TC-10-08 | URL安装-内网地址被拒 | 已登录 | 内网IP | 500 | P0 |
| TC-10-09 | 上传安装-正常 | 有效压缩包 | POST install-local | 200 | P0 |
| TC-10-10 | 上传安装-未上传文件 | 已登录 | 无file | 400 | P0 |
| TC-10-11 | 上传安装-无manifest | 无manifest包 | POST install-local | 500 | P0 |
| TC-10-12 | 启动插件 | 已安装有start脚本 | POST start/{id} | 200running | P0 |
| TC-10-13 | 停止插件 | 运行中插件 | POST stop/{id} | 200stopped | P0 |
| TC-10-14 | 重启插件 | 运行中插件 | POST restart/{id} | 200 | P0 |
| TC-10-15 | 启动-无start脚本 | 无start插件 | POST start | 500 | P0 |
| TC-10-16 | 卸载外部插件 | 已安装外部插件 | POST uninstall | 200目录删除 | P0 |
| TC-10-17 | 卸载内置插件不删目录 | 内置插件 | POST uninstall | 200不删目录 | P1 |
| TC-10-18 | 读取插件配置 | 有config插件 | GET config/{id} | 200 | P0 |
| TC-10-19 | 保存配置-string类型 | 有配置项 | POST config | 200 | P0 |
| TC-10-20 | 保存配置-无效JSON | 已登录 | 非JSON | 400 | P0 |
| TC-10-21 | 获取插件日志 | 有日志 | GET logs/{id} | 200含content | P0 |
| TC-10-22 | 日志-路径遍历 | 已登录 | file=../../etc/passwd | 500 | P0 |
| TC-10-23 | 日志-大文件截断 | 日志>10MB | GET logs | 截断最后10MB | P2 |
| TC-10-24 | 安装后执行install脚本 | manifest含install | POST install | install脚本执行 | P1 |
| TC-10-25 | 操作插件-非法ID | 已登录 | ../等路径 | 500 | P0 |

---

## 模块11: WebSocket 终端模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-11-01 | Linux终端可用性 | Linux系统 | GET /api/ws/status | 200available=true | P0 |
| TC-11-02 | 非Linux终端不可用 | Windows | GET status | 200available=false | P0 |
| TC-11-03 | 建立WS连接 | Linux+已认证 | WS /terminal | 连接成功欢迎消息 | P0 |
| TC-11-04 | 发送命令接收输出 | WS已建立 | 发送echo hello | 收到hello输出 | P0 |
| TC-11-05 | 窗口大小调整 | WS已建立 | 发送resize JSON | pty调整无报错 | P1 |
| TC-11-06 | 会话数达上限拒绝 | 已有10会话 | 第11个连接 | 503会话上限 | P0 |
| TC-11-07 | 断开后资源释放 | WS已建立 | 关闭连接 | pty和进程关闭 | P0 |
| TC-11-08 | 未认证访问终端 | 无JWT | GET terminal | 401 | P0 |
| TC-11-09 | 空闲超时断开 | WS空闲30分钟 | 不发送命令 | 自动关闭清理 | P1 |
| TC-11-10 | 心跳保活 | WS已建立 | 观察30秒 | Ping/Pong保持 | P1 |
| TC-11-11 | 消息大小限制 | WS已建立 | 发送>32KB | 截断或关闭 | P2 |
| TC-11-12 | 默认终端尺寸 | 不指定cols/rows | WS连接 | 120x40 | P2 |
| TC-11-13 | 自定义终端尺寸 | 指定cols/rows | WS?cols=80&rows=24 | 80x24 | P1 |
| TC-11-14 | 开启终端审计日志 | Linux+已认证 | 建立WS | 审计记录开启终端 | P1 |
| TC-11-15 | 关闭终端审计日志 | 终端活跃 | 关闭WS | 审计记录关闭终端 | P1 |

---

## 模块12: 日志审计模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-12-01 | 管理员日志-默认分页 | 存在多条日志 | GET /api/log/admin | 200total+list | P0 |
| TC-12-02 | 管理员日志-自定义分页 | 存在日志 | offset=0&limit=10 | 200最多10条 | P0 |
| TC-12-03 | 按用户过滤 | 多用户日志 | uid=1 | 200仅该用户 | P0 |
| TC-12-04 | 按内容模糊搜索 | 含防火墙日志 | content=防火墙 | 200匹配记录 | P0 |
| TC-12-05 | 按操作类型过滤 | 多类型日志 | action_type=container | 200匹配记录 | P0 |
| TC-12-06 | 按时间范围过滤 | 跨日期日志 | start_time&end_time | 200范围记录 | P1 |
| TC-12-07 | 组合过滤 | 多条件 | uid+type+time | 200同时满足 | P1 |
| TC-12-08 | 空结果 | 无匹配 | action_type=nonexist | 200total=0 | P1 |
| TC-12-09 | 用户名关联 | 用户存在 | GET logs | 含username字段 | P0 |
| TC-12-10 | 用户删除显示未知用户 | 用户已删除 | GET logs | 显示未知用户 | P1 |
| TC-12-11 | 导出CSV | 存在日志 | GET export | 200text/csv+BOM头 | P0 |
| TC-12-12 | 导出CSV-最多50000 | 超50000条 | GET export | 最多50000+Truncated头 | P0 |
| TC-12-13 | 导出CSV限速3次/分 | 多次请求 | 连续4次 | 第4次被限速 | P1 |
| TC-12-14 | 日志统计-按类型 | 多类型日志 | GET stats | 200by_type数组 | P0 |
| TC-12-15 | 日志统计-按用户 | 多用户日志 | GET stats | 200by_user数组 | P0 |
| TC-12-16 | 日志统计-按日期 | 跨多天 | GET stats | 200by_date最多60天 | P0 |
| TC-12-17 | 系统日志文件列表 | Linux | GET /api/log/files | 200文件列表 | P0 |
| TC-12-18 | 查看系统日志 | syslog存在 | GET system?filename=syslog | 200日志内容 | P0 |
| TC-12-19 | 系统日志-路径遍历 | 无 | filename=../../etc/passwd | 400非法文件名 | P0 |
| TC-12-20 | 系统日志-不在允许列表 | 无 | filename=random.txt | 400不允许 | P0 |
| TC-12-21 | 自动归档90天 | 超90天日志 | ArchiveAndClean | gzip归档+DB删除 | P0 |
| TC-12-22 | 归档分批处理 | 大量过期 | 超10000条 | 每批10000+暂停100ms | P1 |
| TC-12-23 | 未认证访问 | 无JWT | GET admin | 401 | P0 |
| TC-12-24 | 操作类型自动检测 | 不同操作 | 写入含关键词日志 | 自动检测type | P1 |

---

## 模块13: 账户管理模块(系统用户)

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-13-01 | 系统用户列表-默认分页 | 管理员已登录+Linux | GET /api/account/list | 200total+list | P0 |
| TC-13-02 | 系统用户列表-自定义分页 | 管理员已登录 | offset=10&limit=20 | 200 | P0 |
| TC-13-03 | 系统用户列表-搜索 | 存在testuser | search=test | 200匹配 | P0 |
| TC-13-04 | 获取当前系统用户 | 管理员已登录 | GET current | 200用户信息 | P0 |
| TC-13-05 | 通过用户名获取详情-存在 | 存在root | GET info/root | 200含uid/gid等 | P0 |
| TC-13-06 | 通过用户名获取详情-不存在 | 管理员已登录 | GET info/nonexist | 404 | P0 |
| TC-13-07 | 创建系统用户-正常 | 管理员已登录 | POST /api/account | 200含username | P0 |
| TC-13-08 | 创建-用户名已存在 | 已存在testuser | 同名创建 | 409 | P0 |
| TC-13-09 | 创建-不传密码自动生成 | 管理员已登录 | 无password | 200含自动密码 | P1 |
| TC-13-10 | 创建-非法用户名 | 管理员已登录 | 特殊字符 | 400 | P0 |
| TC-13-11 | 创建-审计日志 | 管理员已登录 | 创建后查看审计 | 记录创建操作 | P1 |
| TC-13-12 | 修改-修改全名 | 已存在用户 | PUT含display_name | 200 | P0 |
| TC-13-13 | 修改-修改密码 | 已存在用户 | PUT含password | 200 | P0 |
| TC-13-14 | 修改-锁定用户 | 已存在用户 | PUT含locked=true | 200 | P0 |
| TC-13-15 | 修改-解锁用户 | 已锁定用户 | PUT含locked=false | 200 | P0 |
| TC-13-16 | 修改-不存在用户 | 管理员已登录 | PUT nonexist | 404 | P0 |
| TC-13-17 | 修改-空body | 已存在用户 | PUT空{} | 400无修改字段 | P0 |
| TC-13-18 | 删除-正常 | 已存在普通用户 | DELETE /api/account/{name} | 200 | P0 |
| TC-13-19 | 删除-不存在 | 管理员已登录 | DELETE nonexist | 404 | P0 |
| TC-13-20 | 删除-受保护账户root | 管理员已登录 | DELETE root | 403 | P0 |
| TC-13-21 | 删除-受保护账户admin | 管理员已登录 | DELETE admin | 403 | P0 |
| TC-13-22 | 删除-当前服务用户 | 服务运行用户 | DELETE当前用户 | 403 | P0 |
| TC-13-23 | 添加用户到组 | 用户和组存在 | POST groups | 200 | P0 |
| TC-13-24 | 从组移除用户 | 用户在组中 | DELETE groups/{group} | 200 | P0 |
| TC-13-25 | 批量删除用户 | 多个普通用户 | POST batch action=delete | 200 | P0 |
| TC-13-26 | 批量锁定用户 | 多个普通用户 | POST batch action=lock | 200 | P0 |
| TC-13-27 | 批量-含受保护用户 | 含root | POST batch | root在failed中 | P0 |
| TC-13-28 | 批量-不支持操作 | 管理员已登录 | action=create | 400 | P1 |
| TC-13-29 | 批量-空用户列表 | 管理员已登录 | 空数组 | 400 | P1 |
| TC-13-30 | 未认证访问 | 未登录 | GET list无JWT | 401 | P0 |

---

## 模块14: 系统配置模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-14-01 | 获取配置信息 | 管理员已登录 | GET /api/config | 200含Port/Data/Web | P0 |
| TC-14-02 | 更新配置-修改端口 | 管理员已登录 | POST Port=8080 | 200updated+500ms重启 | P0 |
| TC-14-03 | 更新配置-无效JSON | 管理员已登录 | 非JSON | 400 | P1 |
| TC-14-04 | 更新配置-混合有效无效键 | 管理员已登录 | Port+fake_key | 200updated+notFound | P0 |
| TC-14-05 | 更新配置-触发重启 | 管理员已登录 | 修改端口 | 500ms后重启 | P0 |
| TC-14-06 | 更新配置-审计日志 | 管理员已登录 | 修改后查看审计 | 记录更新配置 | P1 |
| TC-14-07 | 检查更新-有可用 | 远端版本更高 | GET version | 200含版本号 | P0 |
| TC-14-08 | 检查更新-已是最新 | 当前最新 | GET version | 200版本号为空 | P0 |
| TC-14-09 | 检查更新-CDN不可达 | 网络不通 | GET version | 500 | P1 |
| TC-14-10 | 执行更新-有可用 | 已缓存更新 | PUT update | 200+重启 | P0 |
| TC-14-11 | 执行更新-已是最新 | 无可用 | PUT update | 200已是最新 | P1 |
| TC-14-12 | 执行更新-下载失败 | CDN不可达 | PUT update | 500 | P1 |
| TC-14-13 | 获取IP地址 | 管理员已登录 | GET ip | 200含internal+internet | P0 |
| TC-14-14 | 获取系统信息 | 管理员已登录 | GET system | 200含OS/CPU/内存 | P0 |
| TC-14-15 | 获取系统能力 | 管理员已登录 | GET capabilities | 200含nginx可用 | P0 |
| TC-14-16 | 未认证访问配置 | 未登录 | POST config无JWT | 401 | P0 |

---

## 模块15: 软件清单模块

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-15-01 | 获取软件列表-Linux | 管理员已登录+Linux | GET /api/software/list | 200含list+os+arch | P0 |
| TC-15-02 | 获取软件列表-Windows | 管理员已登录+Windows | GET list | 200os=windows | P1 |
| TC-15-03 | 列表含正确字段 | 管理员已登录 | GET list | 含name/version/source | P0 |
| TC-15-04 | dpkg源检测 | Debian/Ubuntu | GET list | source=dpkg项 | P0 |
| TC-15-05 | rpm源检测 | CentOS/RHEL | GET list | source=rpm项 | P0 |
| TC-15-06 | 二进制检测-Docker | Docker已安装 | GET list | 含Docker项 | P0 |
| TC-15-07 | 二进制检测-Nginx | Nginx已安装 | GET list | 含Nginx项 | P0 |
| TC-15-08 | 二进制检测-未安装 | 某软件未安装 | GET list | 不含该项 | P0 |
| TC-15-09 | 同名去重apache2/httpd | 同时有两者 | GET list | 仅一个Apache条目 | P1 |
| TC-15-10 | 软件列表为空 | 无包管理器 | GET list | 200list为空 | P2 |
| TC-15-11 | 未认证访问 | 未登录 | GET list无JWT | 401 | P0 |


---

## 模块16: 插件分类功能

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-16-01 | PluginManifest包含category字段 | 已登录 | GET /api/shop/plugins/list | 返回JSON含category字段 | P0 |
| TC-16-02 | PluginInfo API返回category | 已登录 | GET list，检查响应 | 每项含category字段（可为空串） | P0 |
| TC-16-03 | 内置Docker插件category为基础设施 | 已登录 | GET list，找Docker插件 | category=基础设施 | P0 |
| TC-16-04 | 内置Nginx插件category为Web服务 | 已登录 | GET list，找Nginx插件 | category=Web服务 | P1 |
| TC-16-05 | 内置FTP插件category为基础设施 | 已登录 | GET list，找FTP插件 | category=基础设施 | P1 |
| TC-16-06 | 前端默认显示全部标签页 | 登录后访问插件页 | 加载插件页面 | activeCategory=all，显示所有插件 | P0 |
| TC-16-07 | 切换到数据库标签页 | 插件页已加载 | 点击数据库标签 | 仅显示category=数据库的插件 | P0 |
| TC-16-08 | 各标签显示正确数量 | 插件页已加载 | 观察各标签badge | 数量=对应分类插件数 | P0 |
| TC-16-09 | 无category插件不出现在分类中 | 安装无category的第三方插件 | 切换各分类标签 | 该插件仅在全部中出现 | P0 |
| TC-16-10 | 空分类标签badge隐藏 | 某分类无插件 | 观察该分类标签 | badge hidden（count=0） | P1 |


---

## 模块17: 通用安全测试

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-17-01 | 未携带Token访问受保护接口 | 无JWT | GET /api/user/info无Authorization | 返回401 | P0 |
| TC-17-02 | Token过期后请求返回401 | JWT已过期 | 使用过期JWT访问受保护接口 | 返回401，提示token过期 | P0 |
| TC-17-03 | 非管理员无法执行管理员操作 | 普通用户已登录 | POST /api/user/create | 返回403，权限不足 | P0 |
| TC-17-04 | JWT黑名单机制生效 | 已登出JWT | 使用黑名单中JWT访问 | 返回401 | P0 |
| TC-17-05 | 登录接口限速5次/分钟 | 无 | 同一IP 1分钟内连续6次POST /login | 第6次返回429 | P0 |
| TC-17-06 | Token刷新限速10次/分钟 | 已登录 | 同一IP 1分钟内连续11次POST /refresh | 第11次返回429 | P1 |
| TC-17-07 | 文件上传限速10次/分钟 | 已登录 | 同一IP 1分钟内连续11次POST /api/file | 第11次返回429 | P0 |
| TC-17-08 | 文件搜索限速30次/分钟 | 已登录 | 同一IP 1分钟内连续31次GET /api/file/search | 第31次返回429 | P0 |
| TC-17-09 | 日志导出限速3次/分钟 | 已登录 | 同一IP 1分钟内连续4次GET export | 第4次返回429 | P1 |
| TC-17-10 | 数据库密码AES-256-GCM加密 | 创建含密码凭证 | 查数据库原始记录 | enc:前缀+base64 | P0 |
| TC-17-11 | FTP密码AES-256-GCM加密 | 创建FTP用户 | 查数据库encrypted_ftp_pwd字段 | ftp:前缀+base64 | P0 |
| TC-17-12 | API返回凭证密码脱敏 | 已存在凭证 | GET /api/db/1 | password字段为*** | P0 |
| TC-17-13 | JWT Secret不在源码中硬编码 | 无 | grep源码jwt_secret | 仅从config读取，无硬编码值 | P0 |
| TC-17-14 | 加密密钥不在源码中硬编码 | 无 | grep源码encryption_key | 仅运行时生成，无硬编码值 | P0 |
| TC-17-15 | CORS仅允许同源 | 已登录 | Origin与Host不同时请求 | 无Access-Control-Allow-Origin头 | P0 |
| TC-17-16 | CORS同源请求正常 | 已登录 | Origin与Host一致 | 返回正确CORS头 | P0 |
| TC-17-17 | 路径穿越防护 | 已登录 | 文件操作path含../ | 返回400 | P0 |
| TC-17-18 | Shell元字符过滤 | 已登录 | 计划任务command含;rm -rf | 返回400 | P0 |


---

## 模块18: 前端页面测试

| 编号 | 测试项 | 前置条件 | 测试步骤 | 预期结果 | 优先级 |
|------|--------|----------|----------|----------|--------|
| TC-18-01 | 登录页正常加载 | 服务已启动 | 访问登录页URL | 显示用户名/密码表单和登录按钮 | P0 |
| TC-18-02 | 登录表单-空用户名 | 登录页已加载 | 不填用户名直接登录 | 提示用户名不能为空 | P0 |
| TC-18-03 | 登录表单-空密码 | 登录页已加载 | 填用户名不填密码 | 提示密码不能为空 | P0 |
| TC-18-04 | 登录成功跳转概览页 | 正确凭据 | 填写正确账号密码并登录 | 跳转到概览页 | P0 |
| TC-18-05 | 登录失败显示错误 | 错误凭据 | 填写错误密码 | 显示错误提示 | P0 |
| TC-18-06 | 概览页统计数据展示 | 已登录 | 访问概览页 | CPU/内存/磁盘/运行时间数据正常 | P0 |
| TC-18-07 | 容器页Docker列表加载 | 已登录+Docker已安装 | 访问容器页 | 显示Docker容器列表 | P0 |
| TC-18-08 | 容器页未安装Docker提示 | 已登录+Docker未安装 | 访问容器页 | 显示Docker未安装提示 | P0 |
| TC-18-09 | 容器页启动容器 | 运行中容器列表 | 点击启动按钮 | 容器状态变为running | P0 |
| TC-18-10 | 容器页停止容器 | 运行中容器 | 点击停止按钮 | 容器状态变为stopped | P0 |
| TC-18-11 | 监控页图表展示 | 已登录 | 访问监控页 | CPU/内存/网络/磁盘图表正常渲染 | P0 |
| TC-18-12 | 监控页时间范围切换 | 监控页已加载 | 切换到24小时 | 图表数据更新 | P1 |
| TC-18-13 | 文件页目录浏览 | 已登录 | 访问文件页 | 显示根目录文件列表 | P0 |
| TC-18-14 | 文件页进入子目录 | 文件页已加载 | 双击目录项 | 进入子目录并显示内容 | P0 |
| TC-18-15 | 文件页上传文件 | 文件页已加载 | 点击上传选择文件 | 文件上传成功列表刷新 | P0 |
| TC-18-16 | 文件页下载文件 | 文件页已加载 | 点击文件下载 | 浏览器开始下载 | P0 |
| TC-18-17 | 文件页删除确认 | 文件页已加载 | 选中文件点击删除 | 弹出确认对话框 | P0 |
| TC-18-18 | 文件页删除确认后删除 | 确认对话框已弹出 | 点击确认 | 文件删除列表刷新 | P0 |
| TC-18-19 | 安全组页防火墙状态 | 已登录 | 访问安全组页 | 显示防火墙状态和类型 | P0 |
| TC-18-20 | 安全组页添加规则 | 安全组页已加载 | 填写规则并添加 | 规则列表更新 | P0 |
| TC-18-21 | 安全组页删除规则 | 已存在规则 | 点击删除并确认 | 规则从列表移除 | P0 |
| TC-18-22 | 插件页分类标签展示 | 已登录 | 访问插件页 | 显示全部/数据库/Web服务等标签 | P0 |
| TC-18-23 | 插件页分类过滤 | 插件页已加载 | 点击数据库标签 | 仅显示数据库分类插件 | P0 |
| TC-18-24 | 插件页安装插件 | 插件页已加载 | 点击安装输入URL | 安装成功列表刷新 | P1 |
| TC-18-25 | 终端页连接状态 | 已登录+Linux | 访问终端页 | 显示WebSocket连接状态 | P0 |
| TC-18-26 | 终端页命令执行 | 终端已连接 | 输入echo test | 显示test输出 | P0 |
| TC-18-27 | 终端页非Linux提示 | 已登录+Windows | 访问终端页 | 显示终端不可用 | P0 |
| TC-18-28 | 菜单导航-所有菜单可点击 | 已登录 | 依次点击所有菜单项 | 页面正确切换无报错 | P0 |
| TC-18-29 | 刷新页面状态保持 | 已登录 | 在监控页刷新浏览器 | 仍在监控页且数据正常 | P0 |
| TC-18-30 | 404页面展示 | 已登录 | 访问不存在的路由 | 显示404页面 | P1 |
| TC-18-31 | 登出功能 | 已登录 | 点击退出登录 | 返回登录页 | P0 |
| TC-18-32 | Token过期自动跳转登录 | Token即将过期 | 等待Token过期后操作 | 自动跳转到登录页 | P0 |
| TC-18-33 | 数据库页凭证列表 | 已登录 | 访问数据库页 | 显示已保存凭证列表 | P0 |
| TC-18-34 | 数据库页创建凭证 | 数据库页已加载 | 填写信息创建 | 凭证创建成功列表刷新 | P0 |
| TC-18-35 | FTP页用户列表 | 已登录 | 访问FTP页 | 显示FTP用户列表 | P0 |
| TC-18-36 | FTP页创建用户 | FTP页已加载 | 填写信息创建 | 用户创建成功列表刷新 | P0 |
| TC-18-37 | 计划任务页列表 | 已登录 | 访问计划任务页 | 显示任务列表 | P0 |
| TC-18-38 | 计划任务页创建任务 | 计划任务页已加载 | 填写cron和命令 | 任务创建成功 | P0 |
| TC-18-39 | 网站页列表 | 已登录+Nginx | 访问网站页 | 显示网站列表 | P0 |
| TC-18-40 | 日志页展示 | 已登录 | 访问日志页 | 显示操作日志列表 | P0 |
| TC-18-41 | 软件清单页展示 | 已登录 | 访问软件清单页 | 显示已安装软件列表 | P0 |
