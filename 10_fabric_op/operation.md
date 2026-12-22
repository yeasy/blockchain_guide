## 使用运维服务

Fabric Peer 和 Orderer 都内置了运维服务（Operations Service），以 HTTP REST API 的形式供运维人员使用。它独立于背书、排序等网络服务，不使用通道 MSP 做访问控制。

运维服务主要提供以下资源：

* `/logspec`：获取和修改运行时日志级别；
* `/healthz`：检查组件健康状态；
* `/metrics`：在启用 Prometheus provider 时暴露指标；
* `/version`：查看组件版本和构建信息。

示例配置中，Peer 的监听地址为 `127.0.0.1:9443`，Orderer 的监听地址为 `127.0.0.1:8443`。端口号本身不代表 HTTPS：运维服务未启用 TLS 时使用 `http://`，启用后使用 `https://`，并按配置提供客户端证书。

以下配置和地址用于说明自建网络的运维接口。书中的 Raft 实验没有把运维端口作为宿主机访问入口。示例映射到回环地址的排序节点 9443、10443 和 11443 端口用于通道管理，与运维服务不同。

### 配置运维服务

Peer 在 `core.yaml` 的 `operations` 和 `metrics` 段配置：

```yaml
operations:
  listenAddress: 127.0.0.1:9443
  tls:
    enabled: false
    cert:
      file:
    key:
      file:
    clientAuthRequired: false
    clientRootCAs:
      files: []

metrics:
  provider: prometheus
```

对应的常用环境变量前缀为 `CORE_`：

```bash
CORE_OPERATIONS_LISTENADDRESS=127.0.0.1:9443
CORE_OPERATIONS_TLS_ENABLED=false
CORE_METRICS_PROVIDER=prometheus
```

上面的配置仅适合本机调试。TLS 关闭时，任何能连到端点的客户端都可以使用该 API。如果监控系统需要远程访问，应绑定受控内网地址，启用 TLS 和客户端证书认证，并使用独立的运维 CA 签发证书，[不要与通道内组织的 CA 混用](https://hyperledger-fabric.readthedocs.io/en/latest/operations_service.html)。

Orderer 在 `orderer.yaml` 的 `Operations` 和 `Metrics` 段配置：

```yaml
Operations:
  ListenAddress: 127.0.0.1:8443
  TLS:
    Enabled: false
    Certificate:
    PrivateKey:
    ClientAuthRequired: false
    ClientRootCAs: []

Metrics:
  Provider: prometheus
```

对应的常用环境变量前缀为 `ORDERER_`：

```bash
ORDERER_OPERATIONS_LISTENADDRESS=127.0.0.1:8443
ORDERER_OPERATIONS_TLS_ENABLED=false
ORDERER_METRICS_PROVIDER=prometheus
```

如果改用 StatsD，需将 provider 设为 `statsd`，并配置 StatsD 服务的地址和推送间隔。例如，Peer 使用 `CORE_METRICS_STATSD_ADDRESS` 和 `CORE_METRICS_STATSD_WRITEINTERVAL`，Orderer 使用 `ORDERER_METRICS_STATSD_ADDRESS` 和 `ORDERER_METRICS_STATSD_WRITEINTERVAL`。

### 获取和配置日志级别

日志资源为 `/logspec`。

获取日志级别可以发送 GET 请求，返回 JSON 格式对象。以下示例按上述配置，在节点本机访问未启用 TLS 的运维服务：

```bash
$ curl http://127.0.0.1:8443/logspec
{"spec":"info"}
$ curl http://127.0.0.1:9443/logspec
{"spec":"info"}
```

修改日志级别可以发送 PUT 请求，消息内容为 `{"spec":"[<logger>[,<logger>...]=]<level>[:[<logger>[,<logger>...]=]<level>...]"}`。成功时返回 `204 No Content`。例如修改 Gossip 模块日志级别为 DEBUG，全局默认级别仍为 INFO：

```bash
$ curl -X PUT \
  -H 'Content-Type: application/json' \
  -d '{"spec":"gossip=debug:info"}' \
  http://127.0.0.1:9443/logspec
```

启用 TLS 后，日志和指标接口始终需要有效的客户端证书；`/healthz` 和 `/version` 只在 `clientAuthRequired` 为 `true` 时才需要。

### 监控系统组件的健康状态

健康检查资源为 `/healthz`。

可以发送 GET 请求，返回带有健康信息的 JSON 格式对象：

```bash
$ curl http://127.0.0.1:8443/healthz
{"status":"OK","time":"XXXX-YY-ZZT01:02:03.567890Z"}
$ curl http://127.0.0.1:9443/healthz
{"status":"OK","time":"XXXX-YY-ZZT01:02:03.567890Z"}
```

全部检查通过时返回 `200 OK`，否则返回 `503 Service Unavailable` 和未通过的组件名称。Peer 会检查已配置的 Docker 链码运行环境和 CouchDB 状态数据库。

### 获取系统统计信息

指标资源为 `/metrics`。只有当 `metrics.provider` / `Metrics.Provider` 设置为 `prometheus` 时，Fabric 才会在运维服务上暴露 Prometheus 指标。

```bash
$ curl http://127.0.0.1:8443/metrics

# HELP blockcutter_block_fill_duration The time from first transaction enqueuing to the block being cut in seconds.
# TYPE blockcutter_block_fill_duration histogram
blockcutter_block_fill_duration_bucket{channel="businesschannel",le="0.005"} 0
...

$ curl http://127.0.0.1:9443/metrics

# HELP chaincode_launch_duration The time to launch a chaincode.
# TYPE chaincode_launch_duration histogram
chaincode_launch_duration_bucket{chaincode="basic",success="true",le="0.005"} 1
...
```

Orderer 和 Peer 都提供 Go 运行时、gRPC 请求和进程资源等指标。此外，Orderer 还提供切块时间、交易校验和入队时间、发送区块数量等指标，Peer 还提供链码执行、区块处理、账本提交、状态数据库更新等指标。

Prometheus 是拉取方式，由 Prometheus 主动访问 `/metrics`；StatsD 是推送方式，由 Peer 或 Orderer 将指标推送到 StatsD 服务。

在 Prometheus 中查询 `chaincode_shim_request_duration_bucket` 时，在其他标签相同的一组曲线中，每条对应一个延迟上限（标签 `le`），取值是延迟不超过该上限的链码 shim 请求的累计数量。下图以 5 个请求为例，说明这些数值的读法。

![直方图指标的读法：每个上限的计数都包含更小上限内的请求，相邻两行之差才是该区间的请求数](_images/prometheus.svg)

*示意数据，只列出部分上限。*
