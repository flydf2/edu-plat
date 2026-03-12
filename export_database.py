#!/usr/bin/env python3
import os
import yaml
import subprocess
import glob

def get_database_configs():
    """获取所有服务的数据库配置"""
    config_files = glob.glob('/System/Volumes/Data/webcode/service-edt-plat/services/*/configs/config.yaml')
    database_configs = []
    
    for config_file in config_files:
        try:
            with open(config_file, 'r', encoding='utf-8') as f:
                config = yaml.safe_load(f)
            
            # 处理不同的配置结构
            if 'database' in config:
                db_config = config['database']
                if isinstance(db_config, dict):
                    # 处理两种配置格式
                    if 'mysql' in db_config:
                        # 格式1: database.mysql
                        mysql_config = db_config['mysql']
                        host = mysql_config.get('host', 'localhost')
                        port = mysql_config.get('port', 3306)
                        username = mysql_config.get('username', 'root')
                        password = mysql_config.get('password', '')
                        database = mysql_config.get('database', '')
                    else:
                        # 格式2: database直接包含mysql配置
                        host = db_config.get('host', 'localhost')
                        port = db_config.get('port', 3306)
                        username = db_config.get('username', 'root')
                        password = db_config.get('password', '')
                        database = db_config.get('database', '')
                    
                    if database:
                        database_configs.append({
                            'service': os.path.basename(os.path.dirname(os.path.dirname(config_file))),
                            'host': host,
                            'port': port,
                            'username': username,
                            'password': password,
                            'database': database
                        })
        except Exception as e:
            print(f"Error reading {config_file}: {e}")
    
    return database_configs

def export_database_to_string(config):
    """导出数据库为字符串"""
    service = config['service']
    host = config['host']
    port = config['port']
    username = config['username']
    password = config['password']
    database = config['database']
    
    # 使用mysqldump导出数据库
    cmd = [
        'mysqldump',
        '-h', host,
        '-P', str(port),
        '-u', username,
        f'--password={password}',
        '--databases', database,
        '--add-drop-table',
        '--complete-insert',
        '--extended-insert',
        '--no-autocommit',
        '--routines',
        '--triggers',
        '--events'
    ]
    
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, check=True)
        print(f"Successfully exported {database}")
        # 将数据库名替换为 edu_plat
        sql_content = result.stdout.replace(f'CREATE DATABASE IF NOT EXISTS `{database}`', 'CREATE DATABASE IF NOT EXISTS `edu_plat`')
        sql_content = sql_content.replace(f'USE `{database}`', 'USE `edu_plat`')
        return sql_content
    except subprocess.CalledProcessError as e:
        print(f"Error exporting {database}: {e.stderr}")
        return None

def main():
    print("Getting database configurations...")
    configs = get_database_configs()
    
    print(f"Found {len(configs)} database configurations")
    
    all_sql = []
    
    # 添加创建 edu_plat 数据库的语句
    all_sql.append("CREATE DATABASE IF NOT EXISTS `edu_plat`;")
    all_sql.append("USE `edu_plat`;")
    all_sql.append("")
    
    for config in configs:
        print(f"Exporting {config['service']}: {config['database']}")
        sql_content = export_database_to_string(config)
        if sql_content:
            # 移除文件开头的 CREATE DATABASE 和 USE 语句，因为我们已经统一添加了
            lines = sql_content.split('\n')
            filtered_lines = []
            skip_next_use = False
            for line in lines:
                if line.startswith('CREATE DATABASE'):
                    skip_next_use = True
                    continue
                if skip_next_use and line.startswith('USE'):
                    skip_next_use = False
                    continue
                filtered_lines.append(line)
            filtered_sql = '\n'.join(filtered_lines)
            all_sql.append(filtered_sql)
            all_sql.append("")
    
    # 写入合并后的SQL文件
    output_file = "/System/Volumes/Data/webcode/service-edt-plat/edu_plat_combined.sql"
    with open(output_file, 'w', encoding='utf-8') as f:
        f.write('\n'.join(all_sql))
    
    print(f"Successfully combined all databases into {output_file}")
    print("Export completed!")

if __name__ == "__main__":
    main()
