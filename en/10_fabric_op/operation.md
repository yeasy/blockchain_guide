## Using the Operations Service

Peers and orderers expose a separate HTTP operations service for administrators. The REST API runs independently of transaction processing, endorsement, and ordering. Access control is separate from the channel MSP.

The operations service provides the following main resources:

* `/logspec`: Get and change runtime log levels.
* `/healthz`: Check component health.
* `/metrics`: Expose metrics when the Prometheus provider is enabled.
* `/version`: View component version and build information.

Sample configurations typically use `127.0.0.1:9443` as the peer listen address and `127.0.0.1:8443` as the orderer listen address. The port number alone does not indicate HTTPS. If TLS is disabled for the operations service, use plain `http://`. If TLS is enabled, use `https://` and provide a client certificate as configured.

The configurations and addresses below illustrate the operations API for a network you deploy yourself. The Raft lab in this book does not expose operations ports to the host. The orderer ports 9443, 10443, and 11443 mapped to the loopback address in the example serve the separate channel administration API.

### Configuring the Operations Service

Configure a peer in the `operations` and `metrics` sections of `core.yaml`:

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

The corresponding environment variables use the `CORE_` prefix. Common examples include:

```bash
CORE_OPERATIONS_LISTENADDRESS=127.0.0.1:9443
CORE_OPERATIONS_TLS_ENABLED=false
CORE_METRICS_PROVIDER=prometheus
```

The settings above are suitable only for local debugging. When TLS is disabled, any client that can reach the endpoint can use the API. If a monitoring system needs remote access, bind the service to an address on a restricted private network and enable TLS and client certificate authentication. Issue the certificates from a dedicated operations CA, [not from the CA of any organization on a channel](https://hyperledger-fabric.readthedocs.io/en/latest/operations_service.html).

Configure an orderer in the `Operations` and `Metrics` sections of `orderer.yaml`:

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

The corresponding environment variables use the `ORDERER_` prefix. Common examples include:

```bash
ORDERER_OPERATIONS_LISTENADDRESS=127.0.0.1:8443
ORDERER_OPERATIONS_TLS_ENABLED=false
ORDERER_METRICS_PROVIDER=prometheus
```

To use StatsD instead, set the provider to `statsd` and configure the address and write interval. Peers use `CORE_METRICS_STATSD_ADDRESS` and `CORE_METRICS_STATSD_WRITEINTERVAL`, and orderers use `ORDERER_METRICS_STATSD_ADDRESS` and `ORDERER_METRICS_STATSD_WRITEINTERVAL`.

### Getting and Setting Log Levels

The logging resource is `/logspec`.

Send a GET request to retrieve the log levels as a JSON object. The following examples run on the node itself with the configuration above, with TLS disabled for the operations service:

```bash
$ curl http://127.0.0.1:8443/logspec
{"spec":"info"}
$ curl http://127.0.0.1:9443/logspec
{"spec":"info"}
```

To change log levels, send a PUT request with the body `{"spec":"[<logger>[,<logger>...]=]<level>[:[<logger>[,<logger>...]=]<level>...]"}`. A successful request returns `204 No Content`. For example, the following request sets the Gossip module’s log level to DEBUG and keeps the global default at INFO:

```bash
$ curl -X PUT \
  -H 'Content-Type: application/json' \
  -d '{"spec":"gossip=debug:info"}' \
  http://127.0.0.1:9443/logspec
```

When TLS is enabled for the operations service, the logging and metrics endpoints always require a valid client certificate. The `/healthz` and `/version` endpoints require one only if `clientAuthRequired` is `true`.

### Monitoring System Component Health

The health check resource is `/healthz`.

Send a GET request to retrieve a JSON object containing health information:

```bash
$ curl http://127.0.0.1:8443/healthz
{"status":"OK","time":"XXXX-YY-ZZT01:02:03.567890Z"}
$ curl http://127.0.0.1:9443/healthz
{"status":"OK","time":"XXXX-YY-ZZT01:02:03.567890Z"}
```

The service returns `200 OK` if all checks pass. Otherwise, it returns `503 Service Unavailable` and names the components that failed. Peers check the Docker chaincode runtime and the CouchDB state database if they are configured.

### Retrieving System Metrics

The metrics resource is `/metrics`. Fabric exposes Prometheus metrics through the operations service only when `metrics.provider` / `Metrics.Provider` is set to `prometheus`.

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

Both orderers and peers report Go runtime, gRPC request, and process resource metrics. Orderers also report block fill time, transaction validation and enqueue time, and the number of blocks sent. Peers also report chaincode execution, block processing, ledger commits, and state database updates.

Prometheus uses a pull model and queries `/metrics` directly. StatsD uses a push model in which peers or orderers send metrics to a StatsD service.

When you query `chaincode_shim_request_duration_bucket` in Prometheus, each line in a group that shares the other labels corresponds to a latency upper bound, given by the `le` label. Its value is the cumulative number of chaincode shim requests whose latency did not exceed that bound. The following figure uses five requests to show how to read these values.

![Reading histogram metrics. Each count includes the requests under smaller bounds, so the difference between adjacent rows is the number of requests in that interval](_images/prometheus.svg)

*Illustrative data. Only some of the bounds are shown.*
