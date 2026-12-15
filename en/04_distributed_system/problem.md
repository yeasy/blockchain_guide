## The Consistency Problem

When a single server can no longer handle the workload or meet reliability requirements, a cluster can distribute the work across many machines. Google’s search infrastructure, for example, uses hundreds of thousands of servers to handle billions of queries a day.

Scaling out introduces a problem that researchers have studied for decades. Nodes can receive requests in different orders, run at different speeds, or fail midway through an update. What can a client expect to see when it reads from different nodes?

### Definition and Importance

A **consistency model** specifies which results clients may observe when they perform a sequence of operations on shared data.

One way to keep replicas consistent is to run the same deterministic state machine on each node. Replicas that start in the same state and process the same requests in the same order produce identical results. The challenge is to establish that order when clients submit requests to different nodes at the same time.

Why is consistency so important?

Suppose several ticket offices sell seats on a train with multiple stops. How can they avoid selling the same seat twice on overlapping segments of the route?

The problem may seem straightforward. In practice, ticket sales are often allocated by route segment and station. Supporting large numbers of users buying tickets concurrently, however, is difficult. The 12306 website, for example, averages more than 50 billion visits a day during peak periods. Computer systems often have to meet performance and scalability demands far beyond those of the physical world, making the challenge even greater. This is also why major e-commerce platforms improve their systems ahead of each year’s sales season.

*Note: Consistency concerns the state the system presents, regardless of whether the result is correct. For example, if all nodes agree to reject a request, that is also a consistent outcome.*

### Challenges

Computers are fast, but in many respects they are far more fragile than their real-world counterparts. Distributed systems face several common challenges:

* There is no guarantee of when a node will finish processing a request. It may produce an incorrect result, and the node itself may fail at any time.
* To scale, clusters often use asynchronous designs that rely on network messages. Messages may experience unpredictable delays, get lost, or arrive corrupted.

Returning to the train ticket example, readers may already have thought of several promising approaches:

* Before selling a ticket, call the other ticket offices to make sure the sale would not conflict with another one. This amounts to using synchronous calls to prevent conflicts.
* Have the ticket offices agree in advance on nonoverlapping sales periods. For example, the first office can sell tickets from 8 a.m. to 9 a.m., another office gets the next hour, and so on. This uses a token mechanism to prevent conflicts.
* Set up a third-party agency to hold all tickets centrally. Each office checks with the agency before making a sale. This reduces the problem to one of centralized coordination through an intermediary.

These approaches assume that all ticket offices operate normally and that messages are delivered without errors.

More sophisticated solutions are possible, but they all share one basic idea: **serialize concurrent operations that could cause inconsistencies**. This is also the basis of modern approaches to consistency in distributed systems. Because standard computer hardware and software are not reliable enough on their own, engineers must also improve the reliability of critical components.

Conversely, consistency is generally easier to achieve in a cluster with robust, high-performance nodes and a high-bandwidth, low-latency network.

Actual conditions, however, can be worse than expected. The 2015 paper “Taming Uncertainty in Distributed Systems with Help from the Network” reported that even a midsize data center with specialized equipment and redundant networks experienced as many as 12 network failures a month.

### Requirements for Consistency

Formally, the process by which a distributed system reaches agreement should satisfy three requirements:

* Termination: The system reaches a decision in finite time.
* Agreement: All nodes that reach a decision ultimately decide on the same value.
* Validity: The value decided on must have been proposed by some node.

Termination is straightforward. Completing the process in finite time ensures that the system can provide service, a property known as liveness. This is a prerequisite for a usable computer system. In practice, however, liveness is not always guaranteed. An ATM may display “Service interrupted,” or a phone call may fail to connect.

Agreement seems straightforward, but it has subtler implications. If all decisions must be identical, the algorithm must either return no result or ensure that any result it returns reflects consensus. This property is called safety. The challenge is that the algorithm must account for every possible scenario. Extending a solution to every case often makes the problem harder than it first appears. Suppose only one ticket remains for a particular segment, such as Beijing --> Nanjing. Two ticket offices have each just confirmed that the ticket is available. A passenger arrives at each office almost simultaneously to buy it. From each office’s perspective, its own passenger arrived first. How can the offices agree on the outcome? The answer seems simple enough. Sell the ticket to the passenger who submitted the request first in physical time. But determining which of two requests from different locations came first is difficult. The station clocks may be out of sync or lack precision. According to relativity, time differs across locations in space. A scheme based on absolute timestamps is therefore impractical. What we can do is establish an order for events.

The relative order of events, as represented by a logical clock, is crucial. Once the order is settled, there is no room for disagreement. This is the key to solving many problems in distributed systems: **establish a single global order for events that occur at different times and places, and get everyone to agree on that order**.

Reliable physical clocks often make ordering easier. A high-precision quartz clock has a drift rate of $$10^{-7}$$, while the most accurate atomic oscillator clocks have a drift rate of $$10^{-13}$$. Google used TrueTime, a system based on atomic clocks and GPS, in its distributed database Spanner to keep time differences across data centers within a 10 ms confidence interval. Cost aside, this approach is simple and effective. Ordinary computer clocks, however, have much larger errors, making it difficult for distributed systems to agree on an order.

*Note: In his 1978 paper “Time, Clocks and the Ordering of Events in a Distributed System,” Leslie Lamport drew a parallel between ordering in distributed systems and relativity and introduced the concept of a partial order. According to relativity, there is no absolute time. The relative order of events may therefore be more meaningful.*

The last requirement, validity, sounds complicated but is easy to understand. The agreed-upon result must be an outcome of the nodes’ operations. In the ticket example, if one office decides to sell a ticket to Zhang San and the other decides to sell it to Li Si, the final decision must be either Zhang San or Li Si. It cannot be anyone else.

### Consistency Under Constraints

As the preceding discussion shows, achieving ideal strict consistency is costly unless no node ever fails and communication between nodes takes no time. Under those conditions, the entire system is equivalent to a single machine. In practice, stronger consistency requires synchronous operations, offers limited fault tolerance, and sacrifices some performance and scalability. Real systems typically choose among several levels of consistency, which fall into two broad categories: strong consistency and weak consistency.

The main forms of strong consistency are [sequential consistency](https://en.wikipedia.org/wiki/Sequential_consistency) and [linearizability](https://en.wikipedia.org/wiki/Linearizability):

* Sequential consistency: Leslie Lamport first proposed this relatively strong constraint in his classic 1979 paper “How to Make a Multiprocessor Computer That Correctly Executes Multiprocess Programs.” All processes see the same global execution order (total order), and each process sees its own operations in the order they actually occurred (local order). For example, if a process executes A and then B, the global order seen by all processes must place A before B. If another process executes C and then D, the processes may agree on a global order such as A, B, C, D or A, C, B, D or C, A, B, D or C, D, A, B. These are interleavings of A, B and C, D. Neither B before A nor D before C is allowed. Sequential consistency preserves the partial order imposed by each process’s own instructions without requiring operations from different processes to follow physical time. It is a widely used form of strong consistency. Think of an abacus. Each process’s events are beads on a horizontal rod. Sliding the beads back and forth can change the relative order of events across processes, but the beads on any one rod cannot change their order relative to one another.
* Linearizability: Maurice P. Herlihy and Jeannette M. Wing introduced this strong form of consistency for a single object in their classic 1990 paper “Linearizability: A Correctness Condition for Concurrent Objects.” It adds a real-time ordering requirement to sequential consistency. If operation B starts after operation A finishes, A must precede B in the global order. A linearizable system must appear to have a single copy of the data, with all client operations executing atomically and in sequence. For example, after one client successfully completes a write, a read initiated by another client should return the value written or a newer value. Linearizability is difficult to implement. Current implementations generally rely on global clocks, locks, or consensus algorithms, and performance is often limited.

Causal consistency is weaker than sequential consistency. It requires all processes to observe causally related operations in the same order but allows them to observe concurrent, independent operations in different orders. For example, if someone posts a question and then receives an answer, no one should see the answer before the question. Different people may, however, see two independent answers in different orders.

Strong consistency is difficult to implement. Many applications can relax consistency requirements and perform some operations asynchronously to improve performance and scalability and reduce response latency. Models that relax consistency in some respect are collectively known as weak consistency. Eventual consistency, common in internet applications, allows temporary inconsistencies and stale reads but lets the system converge to a consistent state over time. For example, an online store may let you add an item to your cart and tell you only at checkout that it has sold out.
