## Resource Sharing

Platforms such as Uber and Airbnb let individuals share idle resources over the internet, but several problems remain:

* Platform commissions make sharing expensive.
* User behavior is hard to assess.
* Sharing services are hard to manage.

Blockchain-based models aim to let providers and users trade more directly and reduce friction through shared records. Their value depends on whether they can be more efficient and less expensive than professional providers or intermediary platforms without harming the user experience. Most early projects fell short.

### Short-Term Rentals

A 2016 Goldman Sachs [report on blockchain](https://econotimes.com/Goldman-Sachs-examines-seven-real-world-applications-of-blockchain-technology-213492) argued that it could support identity and reputation management on platforms such as Airbnb. Users could prove who they are and how they have behaved in the past, easing concerns about personal safety and property damage. The idea never became mainstream. Short-term rental platforms still mostly verify identities, manage reviews, and handle disputes themselves.

### Community Energy Sharing

In 2016, the energy company LO3 and ConsenSys formed a joint venture, TransActive Grid, to test the buying and selling of solar power among neighbors in one part of Brooklyn, New York, with a blockchain recording and settling the trades. This became the Brooklyn Microgrid project. The electricity still travels over the local utility’s grid, and residents need regulatory permission to sell it. In late 2019, the project was cleared for a 12-month [regulatory sandbox pilot](https://www.microgridknowledge.com/microgrids/article/11429213/brooklyn-microgrid-moves-ahead-with-pilot-regulatory-sandbox-for-program), in which participants would trade energy attributes rather than replace the utility’s power supply.

Beyond a trading system, such projects also need energy storage, community grids, and metering. Blockchain addresses only recordkeeping and settlement.

### E-Commerce Platforms

E-commerce platforms usually act as intermediaries and arbitrate disputes between buyers and sellers. OpenBazaar tried to support peer-to-peer trade without one. Buyers and sellers could choose a third-party moderator and lock the payment in a multisignature address. In a dispute, the moderator and one of the parties together decided where the money went. Moderators usually charged a fee, so dispute resolution was not free.

OB1, the company behind OpenBazaar, shut down supporting services such as its wallet and search in January 2021 because the user base had not grown enough to sustain the business.

### Data Sharing

Data sharing raises three questions: how to value data, how to exchange and trade it, and how to prevent unauthorized disclosure.

Blockchain can record how data are authorized, used, and paid for, so that the parties can trace them. Once plaintext data have been handed over, however, blockchain cannot stop the recipient from copying or reselling them. In practice, solutions usually combine it with data masking, access control, and privacy-preserving computation, so that data can be used without being revealed.

### Reducing the Risks of Sharing

Sharing platforms also have to mediate disputes. Offline transactions are hard to digitize fully, so besides reputation scores and multiparty assessments, some have tried insurance. In July 2016, Deloitte, Stratumn, and the payment company LemonWay unveiled LenderBot, a [proof of concept](https://econotimes.com/Stratumn-Deloitte-LemonWay-team-up-for-LenderBot-a-micro-insurance-POC-for-sharing-economy-235886). Users could insure items they lent out, such as cameras, phones, and computers, through a chatbot. Each step of the contract was recorded on the Bitcoin blockchain for the parties to verify.
