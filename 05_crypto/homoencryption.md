## 同态加密

### 定义

同态加密（Homomorphic Encryption）是一种特殊的加密方法，允许直接对密文进行计算。计算结果仍是密文，解密后与直接对明文计算的结果相同，但近似计算方案允许存在相应的近似误差。这样，负责计算的一方无需接触数据的内容。

对加密算法 `E`、解密算法 `D` 和明文上的运算 $$\triangle{}$$，如果存在密文上的运算 $$\circ{}$$，满足：

$$D(E(X)\circ{} E(Y)) = X\triangle{}Y$$

则该加密算法对运算 $$\triangle{}$$ 具有同态性。明文和密文上的运算可以不同，例如 Paillier 算法中，两个密文相乘对应明文相加。

按照支持的运算，同态加密可以分为如下几类：

* 部分同态（Partially Homomorphic）：只支持一种运算。例如，Paillier 和 Benaloh 算法支持加法，未经填充的 RSA 和 ElGamal 算法支持乘法；
* 类同态（Somewhat Homomorphic）：同时支持加法和乘法，但能执行的运算次数或电路深度有限；
* 全同态（Fully Homomorphic）：支持任意多次加法和乘法。由于两者可以构造任意算术或布尔电路，因此足以完成任意可计算函数。

### 发展与挑战

同态加密的问题最早在 1978 年由 Ron Rivest、Leonard Adleman 和 Michael L. Dertouzos 提出。直到 2009 年，克雷格·金特里（Craig Gentry）才在论文《Fully Homomorphic Encryption Using Ideal Lattices》中给出第一个全同态方案。

全同态方案的密文带有噪声，噪声随运算累积，过大时便无法正确解密。金特里提出的自举（Bootstrapping）方法可以刷新密文、降低噪声，使计算得以继续，但代价很高：2011 年 [Gentry 和 Halevi 的实现](https://eprint.iacr.org/2010/520)在最大参数下公钥约为 2.3 GB，一次自举需要约 30 分钟。

此后的研究转向[带误差学习（Learning With Errors，LWE）](https://eprint.iacr.org/2011/344)及其环上变体，效率大幅提高。目前主流的方案包括：

* BGV 和 BFV：适合整数的批量精确计算；
* CKKS：适合实数的近似计算，常用于机器学习；
* TFHE：适合布尔电路和查表运算，自举较快。

[OpenFHE](https://github.com/openfheorg/openfhe-development) 等开源库实现了上述方案，一些特定场景也已投入使用。例如，苹果公司[用 BFV 方案](https://machinelearning.apple.com/research/homomorphic-encryption)在不获知用户查询内容的前提下，完成来电识别等查询。

在云计算中，用户可以把加密数据交给第三方处理，只有自己能解密结果。在区块链中，智能合约可以处理密文状态，例如隐藏转账金额。[Zama 协议](https://docs.zama.org/protocol/protocol/overview)就采用这种思路：链下的协处理器执行同态计算，解密密钥则由一组节点以门限方式分管。

全同态加密的计算和存储开销仍远高于明文计算。同态加密本身也不能证明计算方执行了正确的运算，需要时应配合零知识证明等技术。此外，谁持有解密密钥决定了谁能看到数据，设计系统时必须明确。

### 函数加密

函数加密（Functional Encryption）同样支持对加密数据进行计算，但结果是明文。

同态加密的计算结果仍是密文，只有私钥持有者可以解密。函数加密则可以针对函数 f 签发专门的密钥，持有者对 x 的密文解密时直接得到 f(x)，而得不到关于 x 的其他信息。例如，邮件网关可以判断一封加密邮件是否为垃圾邮件，却读不到其内容。

对内积等特定函数，已有较实用的方案；[支持任意电路的方案](https://eprint.iacr.org/2013/451)依赖不可区分混淆等技术，目前仍停留在理论阶段。
