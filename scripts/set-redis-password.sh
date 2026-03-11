#!/bin/bash

# 查找所有包含redis配置的yaml文件
files=$(grep -r "mysql:" --include="*.yaml" /www/wwwroot/edu.eluup.com/configs)

# 遍历每个文件
for file in $(echo "$files" | cut -d: -f1 | uniq); do
    echo "处理文件: $file"
    
    # 使用sed命令将redis密码设置为空
    sed -i '' 's/password:NkKMRtRPdBrCrAii/password: NkKMRtRPdBrCrAii/' "$file"
    
    echo "  ✅ 已将redis密码设置为空"
done

echo "
所有文件处理完成！"
