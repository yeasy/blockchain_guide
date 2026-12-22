## The Internet of Things

Internet of Things (IoT) devices are numerous, widely dispersed, and owned by different parties, yet they often need to verify one another, share data, or make payments. Blockchain can give them a common ledger, but limited computing power, network capacity, and transaction fees are real constraints. Most early projects never got past the proof-of-concept stage.

### Typical Use Cases

Suppose each device has an address linked to an account. Users could pay into the account to retrieve data from remote monitoring stations, check temperature readings, rent servers, or view camera feeds.

In edge computing, large groups of devices must also coordinate among themselves and keep operating when some of them fail. A blockchain can maintain records of permissions and payments that all parties accept, without a central server. Sensor readings are normally processed off-chain, with only digests and settlement results recorded on-chain. Otherwise, storage and fees would be prohibitive.

### Early Experiments

In early 2015, IBM and Samsung demonstrated Autonomous Decentralized Peer-to-Peer Telemetry (ADEPT), a proof of concept that used Ethereum as a shared ledger for IoT devices. In June 2017, IBM and AOS, a Colombian logistics solutions provider, [announced a partnership](https://www.prnewswire.com/news-releases/aos-and-ibm-developing-logistics-and-transportation-solution-built-on-ibm-blockchain-and-watson-iot-300477406.html) to collect data on truck space, loads, and weather through sensors and record them on a blockchain. At that point, the solution was a functional prototype. The Watson IoT Platform behind these efforts was [retired](https://www.theregister.com/2022/11/15/ibm_set_to_retire_watson/) in December 2023.

Startups tried other approaches. US-based Filament enabled industrial devices to communicate directly over long-range wireless networks, execute smart contracts, and make micropayments, with proposed uses such as tracking vending machine inventory and railroad track wear. NeuroMesh, which originated at MIT, focused on device security. Its devices obtained threat information from a blockchain ledger to identify and remove malware.

### Decentralized Physical Infrastructure

More recent projects mostly use token incentives to encourage individuals to deploy devices that together form a network. Helium participants, for example, set up wireless hotspots that provide LoRaWAN connectivity to IoT devices and earn tokens for their contributions. Such projects are known as decentralized physical infrastructure networks (DePIN). See “[DePIN](../15_frontiers/depin.md).”
