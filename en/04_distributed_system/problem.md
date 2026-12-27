## Consistency

When a single server can no longer handle the workload or meet reliability requirements, a cluster can distribute the work across many machines. Google Search, for example, handles [more than 5 trillion searches a year](https://blog.google/products/ads-commerce/ai-personalization-and-the-future-of-shopping/), or over 10 billion a day on average.

Scaling out introduces a problem that researchers have studied for decades. Nodes can receive requests in different orders, run at different speeds, or fail midway through an update. What can a client expect to see when it reads from different nodes?

### Definition and Importance

A **consistency model** specifies which results clients may observe when they perform a sequence of operations on shared data. Models range from strong to weak.

One way to keep replicas consistent is to run the same deterministic state machine on each node. Replicas that start in the same state and process the same requests in the same order produce identical results. The challenge is to establish that order when clients submit requests to different nodes at the same time.

Suppose several ticket offices sell seats on a train with multiple stops. How can they avoid selling the same seat twice on overlapping segments of the route?

Allocating tickets to segments and stations in advance reduces conflicts, but serving huge numbers of concurrent buyers is still hard. While tickets for the 2024 Spring Festival travel season were on sale, China’s 12306 railway ticketing site [averaged 62.21 billion page views a day and peaked at 87.56 billion](https://finance.sina.cn/2024-02-04/detail-inafwyiu3928883.d.html).

*Note: Consistency concerns the state the system presents. It does not guarantee that the result is correct. If every node rejects a request that should have been accepted, the outcome is still consistent.*

### Challenges

Distributed systems face two kinds of uncertainty:

* There is no guarantee of when a node will finish processing a request. It may produce an incorrect result, and the node itself may fail at any time.
* Nodes coordinate through network messages, which may be delayed, lost, duplicated, or corrupted. The length of a delay cannot be predicted.

In the ticket example, several approaches come to mind:

* Before selling a ticket, call the other ticket offices to make sure the seat is free. This uses synchronous calls to prevent conflicts.
* Have the ticket offices agree in advance on nonoverlapping sales periods. For example, the first office can sell tickets from 8 a.m. to 9 a.m., another office gets the next hour, and so on. This uses a token mechanism to prevent conflicts.
* Have a third-party agency hold all tickets. Each office checks with the agency before making a sale. This relies on a central coordinator.

These approaches assume that all ticket offices operate normally and that messages are delivered without errors. They share one idea: **serialize concurrent operations that could cause inconsistencies**. This is also the basis of most approaches to consistency in distributed systems.

Failures are common in practice. The 2015 paper “Taming Uncertainty in Distributed Systems with Help from the Network” [analyzed a year of failure records from several data centers of one internet company](https://cs.nyu.edu/~mwalfish/papers/albatross-eurosys15.pdf). Larger data centers, those with more than a thousand network elements, had about 12 network partitions a month. About half disconnected an entire rack, and half disconnected a single host.

### Requirements for Consistency

For a group of nodes to agree on a value, three requirements must hold:

* Termination: Every nonfaulty node eventually decides.
* Agreement: All nodes that decide choose the same value.
* Validity: The value decided on must have been proposed by some node.

Termination is a liveness property. It means that the system eventually produces a result. Agreement and validity are safety properties. The algorithm may take its time, but the results it returns must never conflict or come from nowhere. If one ticket office proposes selling the last ticket to Zhang San and another proposes Li Si, the outcome must be one of the two.

The difficulty is that the algorithm must handle every possible scenario. Suppose only one ticket remains from Beijing to Nanjing. Two offices have each just confirmed that it is available, and a passenger arrives at each office at almost the same moment. From each office’s perspective, its own passenger came first. Using physical time to decide seems simple, but the two clocks may be out of sync or imprecise. When requests arrive close together, timestamps alone cannot reliably show which came first.

Many distributed systems therefore avoid relying on absolute time. Instead, they **establish a single global order for events on different nodes that everyone accepts**.

Physical clocks can also be used for ordering if their error has a reliable bound. Google’s distributed database Spanner provides TrueTime, an interface built on GPS and atomic clocks. Its [uncertainty is generally less than 10 ms](https://static.googleusercontent.com/media/research.google.com/en//archive/spanner-osdi2012.pdf), and transactions wait out that uncertainty when they commit. Ordinary server clocks are much less accurate. Spanner assumes that a local clock may drift by 200 microseconds per second and synchronizes it with time servers every 30 seconds.

*Note: Leslie Lamport’s 1978 paper “Time, Clocks, and the Ordering of Events in a Distributed System” drew on special relativity, in which no total order of events is the same for all observers. Lamport defined a partial order with the “happened before” relation and used logical clocks to extend it to a total order.*

### Consistency Under Constraints

Strict consistency requires every read to return the most recent write. This is possible only if no node fails and communication takes no time, in which case the whole system is equivalent to a single machine. Real systems choose among weaker models. Stronger models generally require more coordination, which adds latency and makes it harder to stay available when something fails.

Common models of strong consistency include [sequential consistency](https://en.wikipedia.org/wiki/Sequential_consistency) and [linearizability](https://en.wikipedia.org/wiki/Linearizability):

* Sequential consistency: Leslie Lamport proposed this model in the 1979 paper “How to Make a Multiprocessor Computer That Correctly Executes Multiprocess Programs.” All processes see the same global order (total order), and the operations of each process appear in that order as its program specifies. If one process executes A and then B while another executes C and then D, the global order can be any of ABCD, ACBD, ACDB, CABD, CADB, and CDAB. B can never precede A, and D can never precede C. Operations from different processes need not follow real time.
* Linearizability: Maurice P. Herlihy and Jeannette M. Wing introduced this model in their 1990 paper “Linearizability: A Correctness Condition for Concurrent Objects.” It adds a real-time requirement to sequential consistency. If operation B starts after operation A finishes, A must precede B in the global order. The system appears to have a single copy of the data, and each operation takes effect atomically at some instant between its invocation and its response. After one client successfully completes a write, for example, a read that another client then starts should return that value or a newer one. Linearizability applies to single operations on single objects and does not cover transactions that span objects. Implementations typically use consensus algorithms, locks, or clocks with bounded error, and they require considerable coordination.

Causal consistency is weaker than sequential consistency. It requires all processes to observe causally related operations in the same order but allows them to observe concurrent, independent operations in different orders. For example, if someone posts a question and then receives an answer, no one should see the answer before the question. Different people may, however, see two independent answers in different orders.

Relaxing consistency allows some operations to run asynchronously, which reduces response latency and improves availability and scalability. Such models are collectively known as weak consistency. Eventual consistency, common in internet applications, allows clients to read stale data for a time, but [once updates stop, all reads eventually return the last value written](https://www.allthingsdistributed.com/2008/12/eventually_consistent.html). For example, once the last item sells, one replica may show zero units in stock while another still shows one. If the stock level stays unchanged, all replicas will show zero once they receive the update.
