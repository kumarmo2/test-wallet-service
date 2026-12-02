


## APIs


the output structure of my apis would be a generic of 
```go

type Result[T, E] {
    ok: T, `json:"ok"`
    err: E  `json:"err"`
    status: int `json:""`
}

```

whereeven applicable, the validations must be done at the api level.


### create account

- Method PUT

create if not exists or return error  if with same name exists.

- Input
    - unique name
- Output 
    - Account Id


### Deposit

- Input
    - accountId
    - amount

- Output
    - ok output would be total balance if successful
    - err output would be error user readable

### Show balance

- Input
    - accountid

- Output
    - ok output would be balance
    - error output would be user readable error messge


### Transfer

- Input
    - fromAccountId
    - toAccountId
    - amount


- Output
    - ok output would be success message, if the transfer is successful
    - error output would be some user readable error message.



## DB

for db , we need to use the sqlite3, i am not going to build cross-platform and i want persistent. 
the application should take a db directory path where it will look for the db file.(name appropriately yourself)


Db design is for later.


## aplication startup

the app must take a db directory path.

if flag --db-migrate is provided, it should execute the db setup script that will have the 
idempotent schema creation.

if flah -h/--help is provided then it should print the usage of this application.


otherwise, start the service.



