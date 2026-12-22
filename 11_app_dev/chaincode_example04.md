## 学历认证

[examples/example04/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example04/main.go) 演示学校、学生和学历变更记录的链上管理。为便于阅读，示例用派生字符串模拟地址、公钥、私钥和签名。

### 数据结构

* `School`：学校名称、位置、地址、公私钥和学生地址列表；
* `Student`：学生姓名、地址和学历记录 ID 列表；
* `Background`：学历记录 ID、离校时间和状态；
* `Record`：学校对学生学历状态的变更记录。

### 主要交易函数

* `CreateSchool`：创建学校；
* `CreateStudent`：创建学生；
* `EnrollStudent`：学校登记学生入学；
* `UpdateDiploma`：学校更新学生学历状态；
* `GetStudentByAddress`、`GetSchoolByAddress`、`GetRecordByID`、`GetBackgroundByID`、`GetRecords`：读取状态。

同一学校不能重复登记同一学生；学校只能更新本校已登记学生的学历状态，且不能重复写入相同状态。本例只演示业务流程，其中的模拟私钥保存在账本中，任何能读取账本的人都能冒充学校。真实系统的私钥绝不能上链，应由客户端保管；合约则通过 `ctx.GetClientIdentity()` 核对提交交易的证书身份。
