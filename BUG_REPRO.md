# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

任务列表接口凭空多出一批空任务，帮我修掉。

现象：

1. POST /tasks 建任务返回 201，返回体内容都对；但紧接着 GET /tasks 返回的条数是实际任务数的两倍。建 2 个任务，列表里有 4 条，其中 2 条 id、team、cabin、status 全是空字符串，power_kw 是 0，created_at / deadline / updated_at 都是 0001-01-01T00:00:00Z。
2. 只建 1 个任务时列表返回 2 条（1 条空的 + 1 条真实的）。一个任务都没建时列表返回 []，看起来是正常的。
3. 按 id 单查 GET /tasks/{id} 完全正常，能查到刚建的任务，字段都对。所以数据本身没问题，只有列表不对。
4. 配了 MICROGRID_STORE_PATH 的话，进程退出时写出的快照文件里也带着这些空记录，重启之后它们还会被读回来。
5. 前端任务台账页面因此每隔一行就是一条空白记录，按列表条数做统计的运维脚本数字也全错。

复现：连着建两个任务（team-1 / cabin-A，deadline 取一个远期时间），然后 GET /tasks，对比条数和内容。

期望行为：
- 列表条数等于实际创建的任务数，不含任何空记录；
- 每条都带自己的 id / team / cabin / power_kw / status，并且与单查结果一致；
- 列表按 id 升序返回；空库仍然返回 []。

仓库里已有的测试能覆盖到这个行为。修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t016-01
- 仓库地址：https://github.com/11DingKing/go-eb409f-t016-01.git
- parent SHA：fcc16e6496de6b8c84357bfe0e65029265575c9d

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t016-01.git bug-repro
cd bug-repro
git checkout --detach fcc16e6496de6b8c84357bfe0e65029265575c9d
go test -timeout=120s ./internal/httpapi/ ./internal/store/ -run "TestListTasksReturnsOnlyStoredTasks|TestListTasksMatchesSingleTaskFetch|TestStoreCreateGetList|TestStoreListByStatus" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/httpapi/ ./internal/store/ -run "TestListTasksReturnsOnlyStoredTasks|TestListTasksMatchesSingleTaskFetch|TestStoreCreateGetList|TestStoreListByStatus" -count=1 -v
=== RUN   TestListTasksReturnsOnlyStoredTasks
    tasks_listing_test.go:35: expected exactly 2 tasks in the listing, got 4: [{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"a1","team":"team-1","cabin":"cabin-A","power_kw":3,"created_at":"2026-08-17T05:17:48.933462673Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:17:48.933462798Z"},{"id":"b1","team":"team-1","cabin":"cabin-A","power_kw":3,"created_at":"2026-08-17T05:17:48.931869131Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:17:48.93186959Z"}]
--- FAIL: TestListTasksReturnsOnlyStoredTasks (0.01s)
=== RUN   TestListTasksMatchesSingleTaskFetch
    tasks_listing_test.go:68: expected exactly 1 task in the listing, got 2: [{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"only","team":"team-2","cabin":"cabin-B","power_kw":7.5,"created_at":"2026-08-17T05:17:48.936240798Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:17:48.936240965Z"}]
--- FAIL: TestListTasksMatchesSingleTaskFetch (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpapi	0.054s
=== RUN   TestStoreCreateGetList
    store_test.go:45: expected 1 task, got 2
--- FAIL: TestStoreCreateGetList (0.00s)
=== RUN   TestStoreListByStatus
--- PASS: TestStoreListByStatus (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/store	0.032s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/httpapi/ ./internal/store/ -run "TestListTasksReturnsOnlyStoredTasks|TestListTasksMatchesSingleTaskFetch|TestStoreCreateGetList|TestStoreListByStatus" -count=1 -v
=== RUN   TestListTasksReturnsOnlyStoredTasks
    tasks_listing_test.go:35: expected exactly 2 tasks in the listing, got 4: [{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"a1","team":"team-1","cabin":"cabin-A","power_kw":3,"created_at":"2026-08-17T05:18:24.656226801Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:18:24.656226842Z"},{"id":"b1","team":"team-1","cabin":"cabin-A","power_kw":3,"created_at":"2026-08-17T05:18:24.656202634Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:18:24.656202676Z"}]
--- FAIL: TestListTasksReturnsOnlyStoredTasks (0.00s)
=== RUN   TestListTasksMatchesSingleTaskFetch
    tasks_listing_test.go:68: expected exactly 1 task in the listing, got 2: [{"id":"","team":"","cabin":"","power_kw":0,"created_at":"0001-01-01T00:00:00Z","deadline":"0001-01-01T00:00:00Z","status":"","attempts":0,"updated_at":"0001-01-01T00:00:00Z"},{"id":"only","team":"team-2","cabin":"cabin-B","power_kw":7.5,"created_at":"2026-08-17T05:18:24.656289009Z","deadline":"2099-01-01T00:00:00Z","status":"pending","attempts":0,"updated_at":"2026-08-17T05:18:24.656289051Z"}]
--- FAIL: TestListTasksMatchesSingleTaskFetch (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpapi	0.002s
=== RUN   TestStoreCreateGetList
    store_test.go:45: expected 1 task, got 2
--- FAIL: TestStoreCreateGetList (0.00s)
=== RUN   TestStoreListByStatus
--- PASS: TestStoreListByStatus (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/store	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/httpapi/ ./internal/store/ -run 'TestListTasksReturnsOnlyStoredTasks|TestListTasksMatchesSingleTaskFetch|TestStoreCreateGetList|TestStoreListByStatus' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：GET /tasks 的条数与每条完整内容（id/team/cabin/power_kw/status）、与 GET /tasks/{id} 的一致性、按 id 升序，以及空库返回 []；断言完整内容而不只是长度
6. 不得通过修改或跳过测试、放宽断言使结果变绿
