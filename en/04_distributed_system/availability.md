## Measuring Availability

Availability measures how often a system can successfully provide service when needed. It is commonly expressed as a percentage of time or as a request success rate. Reliability is a system’s ability to operate correctly under specified conditions for a specified period. High reliability generally improves availability, but the two concepts are distinct.

Three [related concepts](https://sre.google/sre-book/service-level-objectives/) are used to describe the quality of a service:

* Service-level indicator (SLI): A measured value, such as the request success rate or response latency.
* Service-level objective (SLO): A target for an SLI, such as a request success rate of at least 99.9%.
* Service-level agreement (SLA): An agreement with users that specifies the consequences of missing the target, such as a refund.

### Measuring Availability in Nines

Availability is often expressed as a number of “nines.” The following table shows the downtime allowed at each level, based on a 365-day year.

| Nines   | Availability | Allowable Annual Downtime |
|--------|-----------:|-------------------:|
| One nine |        90% |           36.5 days |
| Two nines |        99% |           3.65 days |
| Three nines |      99.9% |          8.76 hours |
| Four nines |     99.99% |        52.6 minutes |
| Five nines |    99.999% |        5.26 minutes |
| Six nines |   99.9999% |        31.5 seconds |
| Seven nines |  99.99999% |        3.15 seconds |

Cloud services give a sense of scale. The [Amazon EC2 SLA](https://aws.amazon.com/compute/sla/) promises monthly availability of 99.5% for a single instance and 99.99% for deployments across multiple availability zones. Each additional nine cuts the allowed downtime to one-tenth and raises the cost. Five nines leaves only about five minutes of downtime a year, which is hard to achieve if people must handle every failure manually.

### Two Key Time Metrics

Two metrics describe how often a system fails and how quickly it recovers:

* MTBF (Mean Time Between Failures) is the average time from one failure to the next, including both normal operation and repair.
* MTTR (Mean Time to Repair) is the average time from a failure to the return to normal operation.

Together they determine availability:

Availability = (MTBF - MTTR) / MTBF

For example, with an MTBF of 1,000 hours and an MTTR of 1 hour, availability is 99.9%. Doubling the MTBF or halving the MTTR raises it to 99.95%.

### Improving Availability

There are two basic ways to improve availability. One is to use more reliable hardware and software so that individual components fail less often, which increases MTBF. The other is to eliminate single points of failure and automate detection and failover, which reduces MTTR.

A single component can be only so reliable. Going further requires primary-replica, active-active, or similar configurations in which several nodes share the work a single node once performed. Suppose each node is available 99% of the time, failures are independent, and failover time is negligible. With three nodes, if any one of them can provide the service, overall availability reaches 99.9999%. If the system uses majority consensus and needs at least two nodes, overall availability is about 99.97%.

In real systems, a power outage in one data center or a shared software bug can take down several nodes at once, so availability is often lower than these estimates. Replicas should therefore be spread across separate failure domains.
