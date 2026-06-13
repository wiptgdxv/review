-- Canal 订阅 Binlog 需要的账号，与 deploy/canal/conf/example/instance.properties 中的
-- canal.instance.dbUsername / canal.instance.dbPassword 保持一致。
CREATE USER IF NOT EXISTS 'canal'@'%' IDENTIFIED WITH mysql_native_password BY 'canal';
GRANT SELECT, REPLICATION SLAVE, REPLICATION CLIENT ON *.* TO 'canal'@'%';
FLUSH PRIVILEGES;
