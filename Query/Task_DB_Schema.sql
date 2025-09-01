use DT_Client ; 

CREATE TABLE DT_Task (
    TaskID bigint Primary key not null AUTO_INCREMENT,
    TaskName varchar(255) NOT NULL,
    TaskDiscription varchar(255) NOT NULL,
    last_Modified_Date timeStamp NOT NULL DEFAULT (now()),
    Is_Visible boolean NOT NULL DEFAULT (true)
);