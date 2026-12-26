## The Chaincode Lifecycle

Fabric 2.0 introduced a new chaincode lifecycle. In Fabric 1.x, anyone who satisfied the instantiation policy could activate chaincode for the whole channel. Under the new lifecycle, enough organizations must approve the same definition before the chaincode takes effect.

This section uses `peer lifecycle chaincode` to manage chaincode in Fabric 2.5 LTS and Fabric 3.x. For the legacy commands and their limits, see [Managing Chaincode (Legacy Lifecycle)](chaincode.md).

### Chaincode Lifecycle Overview

Deploying chaincode in Fabric 2.5 LTS and Fabric 3.x involves four main steps, as shown in Figure 10-1.

1.  **Package**. Create a `.tar.gz` chaincode package. The package contains either source code and metadata or connection information and metadata for an external chaincode service.
2.  **Install**. Install the chaincode package on every peer that needs to run the chaincode.
3.  **Approve**. Each organization independently decides whether to approve a specific chaincode definition, including its version, endorsement policy, and other parameters.
4.  **Commit**. Once enough organizations approve the definition to satisfy the lifecycle endorsement policy (a majority by default), the definition is committed to the channel and takes effect.

If the definition requires initialization and the current version has not been initialized, initialize it before invoking or querying the chaincode.

![The current chaincode lifecycle. Organizations install and approve separately, one organization commits, and peers check for a majority when they validate the block](_images/chaincode_lifecycle_v2.svg)

Figure 10-1. Chaincode deployment in Fabric 2.x and later.

The commit involves two checks. A peer endorses only if its own organization has approved the same definition. When peers validate the block, they check that these endorsements satisfy the lifecycle endorsement policy. Before committing, run `peer lifecycle chaincode checkcommitreadiness` to see which organizations have approved.

### Deploying exp02 on the Test Network

First, complete [Running a Fabric Network in Containers](../09_fabric_deploy/start_docker.md) to join the orderers and peers to `businesschannel` and configure the anchor peers. Run the following commands from the `hyperledger_fabric/v3.1.4` directory in the same sample repository. This lab uses the `exp02` chaincode, with definition version `1.0` and an initial sequence number of `1`.

#### 1. Package the Chaincode, Start the Service, and Install the Package

```bash
make -j1 test_cc_install
make -j1 test_cc_queryinstalled
```

The lab runs chaincode as an external service (Chaincode as a Service, or CCAAS). The [sample script](https://github.com/yeasy/docker-compose-files/blob/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v3.1.4/scripts/test_cc_install_host.sh) packages the connection details, including `exp02-ccaas:9999`, builds and starts the service container, then runs `peer lifecycle chaincode install` on all four peers. The installation query returns `exp02:` followed by the package hash. The script handles this ID automatically.

Both package types follow the same approval and commit process. A source package provides code and metadata to the peer’s builder. An external service package supplies connection details and metadata. The lab builds the service image separately, and peers connect to it over the container network.

#### 2. Have Both Organizations Approve the Same Definition

```bash
(
  set -e
  make -j1 test_cc_approveformyorg

  ready=$(docker exec -i fabric-cli bash -se <<'FABRIC'
cd /tmp
source scripts/func.sh >&2
setEnvs 1 0 >&2
peer lifecycle chaincode queryapproved \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" --sequence 1 --output json >&2
peer lifecycle chaincode checkcommitreadiness \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" \
  --version "$CC_INIT_VERSION" --sequence 1 --init-required \
  --signature-policy "OR ('Org1MSP.member','Org2MSP.member')" --output json
FABRIC
  )
  printf '%s\n' "$ready"
  printf '%s\n' "$ready" | python3 -c '
import json, sys
approvals = json.load(sys.stdin)["approvals"]
for org in ("Org1MSP", "Org2MSP"):
    if approvals.get(org) is not True:
        sys.exit(f"{org} has not approved this definition")
'
)
```

The script runs `peer lifecycle chaincode approveformyorg` as an administrator of each organization. Check that Org1 approved version `1.0` at sequence `1`. The readiness check uses the same initialization requirement and endorsement policy as the approved definition. A successful query can still return `false`. Proceed to step 3 only if the check succeeds and both `Org1MSP` and `Org2MSP` show `true`.

All organizations must approve the same definition parameters. Each organization chooses its own package ID. An organization that approves the definition but does not run the chaincode can omit the local package ID.

#### 3. Commit the Definition and Check the Results

```bash
make -j1 test_cc_commit

docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 &&
   peer lifecycle chaincode querycommitted --channelID "$APP_CHANNEL" --name "$CC_02_NAME"'
```

The script calls `peer lifecycle chaincode commit` to collect enough organization signatures to satisfy the lifecycle endorsement policy and commit the definition to the channel. The query results should include `exp02`, version `1.0`, and sequence number `1`. Installation affects only the target peer. Committing the definition makes it effective on the channel.

#### 4. Initialize the Chaincode, Transfer Funds, and Query Balances

```bash
make -j1 test_cc_invoke_query
```

The chaincode definition in this example requires initialization. On the first invocation, the script uses `--isInit` to set the balances of accounts `a` and `b` to 100 and 200, respectively. The script then uses `peer chaincode invoke` to make two transfers of 10 each from `a` to `b`. It uses `peer chaincode query` to read the balance of `a` from peers in different organizations. On a fresh ledger, the three queries should return **100, 90, and 80**, in that order. After the transactions are committed, both organizations can query the same ledger and read a balance of 80 for `a` and 220 for `b`.

Use a fresh ledger for this exercise. On the same ledger, a second initialization of version `1.0` fails, and rerunning the transfers changes the expected balances. To repeat the exercise, follow the [lab cleanup instructions](../09_fabric_deploy/start_docker.md), restart the network, and rejoin the channel.

### Upgrading Chaincode

In Fabric 2.x and 3.x, upgrading chaincode requires updating its definition. The following procedure describes the general process. This lab does not perform an upgrade.

1.  **Package & Install**. Package and install the new version of the code (for example, 1.1). This generates a new package ID.
2.  **Approve**. Organizations approve the new definition. Be sure to **increment the sequence number** (for example, `--sequence 2`), update the version number, and specify the new `package-id`.
3.  **Commit**. Commit the new definition.

To change only the endorsement policy, increment the sequence number, then approve and commit the new definition. Each peer continues to use the package its organization selected. You can keep the same version without repackaging or reinstalling the code.

With `--init-required`, Fabric compares the current version with the version recorded at initialization. For example, suppose you initialized version `1.0` at sequence `1`. If you change the policy at sequence `2` and keep version `1.0`, do not use `--isInit` again. Fabric would reject the duplicate initialization. If you upgrade to `1.1` and still require initialization, invoke the initialization function with `--isInit` before other calls.

### Summary

The new lifecycle divides the decision to deploy chaincode among the organizations on a channel. Installation affects only an organization’s own peers, each organization approves the definition independently, and the commit must satisfy the lifecycle endorsement policy. Upgrades and endorsement policy changes follow the same process.
