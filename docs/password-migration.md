# 饮食管理账号密码升级

本地后端使用 Argon2id，参数为 19 MiB、2 次迭代、并行度 1，每次生成新的 16 字节随机盐和 32 字节摘要。编码包含算法、版本、参数、盐和摘要，存放于原来的 `users.password` 列。参考 [OWASP 密码存储指南](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html) 和 [Go Argon2 文档](https://pkg.go.dev/golang.org/x/crypto/argon2)。

## 版本与兼容

- 应用现有的 GORM AutoMigrate 会新增 `password_version` 列。既有记录的版本为 0。成功验证旧密码时，程序通过带版本条件的单条 UPDATE 同时替换密码字段并把版本改为 1。密码错误时不写库。
- 新注册直接保存版本 1。未知版本和损坏的哈希均不能用于登录，不会降级为明文比较。若首次升级遇到另一条登录请求先写入，程序会重新验证已经保存的哈希。
- 登录和注册的表单、成功响应和 JWT 字段保持不变。账号持久化失败时不签发令牌。每进程最多并发计算 4 个密码哈希，超出容量或持久化不可用时返回 HTTP 503。
- 不要同时使用仍按明文验证的旧后端。一旦账号升级，旧二进制无法正确验证新记录。若需回退，应保留能识别新格式的登录逻辑。

## 可选的存量迁移

只升级代码不会修改已有数据库，未登录的旧记录会保留原值。批量工具可处理这些记录，包括已软删除的账号，不会恢复已删除账号。它不更改表结构。

1. 核对运行目录中的 `config-myself.yaml` 指向预期数据库，先做好受限访问的数据库备份。不要输出或分享该文件和原始账号表。历史备份仍可能包含旧格式数据。
2. 先让新版应用完成表结构迁移，停止仍写入旧格式的实例。
3. 在仓库根目录运行 `go run ./cmd/migrate-passwords`，此操作只统计版本 0 的记录数。
4. 确认目标库和统计无误后，可用 `go run ./cmd/migrate-passwords -apply` 执行迁移。按主键每批读取 50 条，逐行提交并检查版本，已完成的行在重跑时会被跳过。
5. 再次运行不带参数的统计命令，核实剩余数量为 0。旧密码曾以明文保存的风险无法通过重新编码消除，必要时另行安排用户重置。

## 测试

运行 `go test ./...`、`go test -race ./...` 和 `go vet ./...`。测试用的 Redis 是临时实例。

MySQL 集成测试使用 `integration` 标签。仅在专用、禁用网络的临时实例中创建两个全空数据库 `meal_auth_test`、`meal_batch_test`，临时实例通过私有目录下的 `mysql.sock` 访问。测试通过 `MEAL_AUTH_TEST_SOCKET` 读取套接字路径，不使用应用配置。测试会在这两个测试库中建表并插入合成账号，每次使用新库。

```bash
MEAL_AUTH_TEST_SOCKET=/tmp/meal-auth-test/mysql.sock go test -tags integration -count=1 -v ./handler ./cmd/migrate-passwords
```
