#!/bin/bash

# Fix MySQL permission for edu_plat user
ssh root@123.56.22.187 << 'EOF'
mysql -u root -pbaad314455cbad0c << SQL
GRANT ALL ON *.* TO 'edu_plat'@'localhost';
FLUSH PRIVILEGES;
SHOW GRANTS FOR 'edu_plat'@'localhost';
SQL
EOF