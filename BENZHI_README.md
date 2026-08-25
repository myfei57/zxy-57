基于 Go 实现的智慧电梯群控系统项目，一款后端服务，完成厅召分配、轿厢调度、门区控制、消防联动、维保锁定与能耗核算。

## 项目简介

ElevatorGroup 面向写字楼梯群场景，将楼栋、轿厢、厅召、派梯、门区、消防、维保、能耗、配额与审计组织为完整控制链。系统以文件目录持久化运行状态，不依赖数据库，提供 4 个控制台页面（elevators / calls / dispatch / alarms）与 JSON API。

## 构建与运行

环境要求：Go 1.23+，可离线构建（vendor 已随仓库提供）。

```bash
go build -mod=vendor -o elevgroup.exe ./cmd/elevgroup
./elevgroup.exe -addr :8080 -data ./data
```

启动后访问：

- http://localhost:8080/elevators 轿厢状态页
- http://localhost:8080/calls 厅召页
- http://localhost:8080/dispatch 派梯页
- http://localhost:8080/alarms 告警页

健康检查：http://localhost:8080/api/health

## 主要 API

- POST /api/hallcalls 登记厅召并自动派梯
- POST /api/cars/{id}/move 轿厢驶向目标楼层
- POST /api/cars/{id}/stop 轿厢停站
- POST /api/cars/{id}/load 轿厢载客
- POST /api/doors/{id}/reopen 门区重开
- POST /api/dispatch/batch-stop 夜间批量停梯
- POST /api/fire/trigger 消防联动返基
- POST /api/maintenance/start 维保锁梯
- POST /api/maintenance/close 维保结束解锁
- GET /api/energy/report 能耗报表
- POST /api/snapshot/save 保存运行快照

## Docker

```bash
bash build_benzhi_docker.sh
docker run --rm -p 8080:8080 elevgroup:local
```
