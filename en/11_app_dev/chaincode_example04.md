## Verifying Academic Credentials

[examples/example04/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example04/main.go) demonstrates on-chain management of schools, students, and records of changes to academic credentials. For readability, the example uses derived strings to simulate addresses, public keys, private keys, and signatures.

### Data Structures

* `School` stores a school’s name, location, address, public and private keys, and list of student addresses.
* `Student` stores a student’s name, address, and list of academic record IDs.
* `Background` stores an academic record ID, the date the student left school, and the credential status.
* `Record` records a change a school makes to a student’s credential status.

### Main Transaction Functions

* `CreateSchool` creates a school.
* `CreateStudent` creates a student.
* `EnrollStudent` lets a school enroll a student.
* `UpdateDiploma` lets a school update a student’s credential status.
* `GetStudentByAddress`, `GetSchoolByAddress`, `GetRecordByID`, `GetBackgroundByID`, and `GetRecords` read state.

A school can enroll a student only once and update credentials only for its own students. It cannot record the same status twice in succession. This example illustrates only the business workflow. Its simulated private keys are stored on the ledger, so anyone who can read the ledger can impersonate a school. In a real system, private keys must never be stored on-chain. The client keeps them, and the contract uses `ctx.GetClientIdentity()` to check the certificate identity that submitted the transaction.
