## Availability Metrics

Availability measures how often a system can successfully provide service when needed. It is commonly expressed as a percentage of time or as a request success rate. Reliability focuses on a system’s ability to operate correctly under specified conditions for a specified period. High reliability generally improves availability, but the two concepts are distinct. Highly available distributed systems often require a range of complex mechanisms to maintain availability.

Service availability is typically assessed using service-level agreements (SLAs), service-level indicators (SLIs), and service-level objectives (SLOs).

### Measuring Availability in Nines

Perfect availability does not exist. Many industries measure high availability in terms of the number of “nines.”

The number of nines gives a rough estimate of the probability that a system can provide service. The concept originated in telecommunications.

The following table shows the approximate annual downtime allowed at each availability level.

| Nines   | Availability | Allowable Annual Downtime | Typical Use Case |
|--------|-----------:|-------------------:|----------|
| One nine |        90% |           1.2 months | Basic testing |
| Two nines |        99% |             3.6 days | Standard single-server system |
| Three nines |      99.9% |           8.7 hours | Standard cluster |
| Four nines |     99.99% |          52.5 minutes | High availability |
| Five nines |    99.999% |             5 minutes | Carrier-grade systems |
| Six nines |   99.9999% |              31 seconds | Exceptionally stringent requirements |
| Seven nines |  99.99999% |               3 seconds | N/A      |

In general, a single-server system should achieve at least two nines of availability, and a typical enterprise information system should achieve three. Products from a few leading companies, such as Amazon and Oracle, can achieve four nines or more. Large financial and telecommunications systems target five nines, allowing at most about five minutes of service outages per year. Systems that exceed five nines are rare because achieving that level of availability is usually extremely expensive.

### Two Key Time Metrics

Two basic metrics describe how often a system is likely to fail and how quickly it can recover from a failure.

* MTBF (Mean Time Between Failures) is the expected length of time a system can operate without a failure.
* MTTR (Mean Time to Repair) is the expected time it takes a system to resume normal operation after a failure.

MTBF measures how frequently a system fails. A short MTBF often indicates low availability. MTTR reflects the system’s ability to restore service after a failure. A long MTTR means that once the system fails, it takes a long time to restore service.

A highly available system should have the longest possible MTBF and the shortest possible MTTR.

### Improving Availability

How can we improve availability? There are two basic approaches. One is to make each component more reliable to increase MTBF. The other is to eliminate single points of failure and automate recovery to reduce MTTR.

Most IT professionals have seen how an ordinary laptop may need a reboot every so often, while a dedicated Linux or Unix server may run for months or even years without a problem. Similarly, a typical home router is more prone to failure than a production-grade router. These examples illustrate differences in the reliability of individual components. Simply upgrading the hardware or software at a single point of failure can improve reliability.

There is a limit, however, to the availability a single node can provide. Further gains require eliminating single points of failure. In primary-replica or active-active configurations, for example, multiple nodes share the work a single node once performed. This can increase the overall probability that the service will be available to users. Improving availability is one of the main reasons to use distributed systems.
