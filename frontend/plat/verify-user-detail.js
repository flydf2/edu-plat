import fs from 'fs/promises';
import path from 'path';

async function verifyUserDetailFile() {
  try {
    // 读取UserDetail.vue文件
    const filePath = path.join(process.cwd(), 'src/views/admin/UserDetail.vue');
    const fileContent = await fs.readFile(filePath, 'utf-8');
    
    // 检查是否还存在错误的属性名
    const errors = [];
    
    if (fileContent.includes('certification_status')) {
      errors.push('发现错误的属性名: certification_status');
    }
    
    if (fileContent.includes('teaching_experience')) {
      errors.push('发现错误的属性名: teaching_experience');
    }
    
    if (fileContent.includes('specialty')) {
      errors.push('发现错误的属性名: specialty');
    }
    
    // 检查是否使用了正确的属性名
    const correctProperties = [
      { name: 'verification_status', found: fileContent.includes('verification_status') },
      { name: 'experience_years', found: fileContent.includes('experience_years') },
      { name: 'major', found: fileContent.includes('major') }
    ];
    
    correctProperties.forEach(prop => {
      if (!prop.found) {
        errors.push(`未找到正确的属性名: ${prop.name}`);
      }
    });
    
    // 输出检查结果
    console.log('====== UserDetail.vue 属性名检查结果 ======');
    if (errors.length === 0) {
      console.log('✅ 成功! 所有属性名都已正确修复。');
    } else {
      console.log('❌ 发现以下问题:');
      errors.forEach(error => console.log(`  - ${error}`));
    }
    console.log('=====================================');
  } catch (error) {
    console.error('验证过程中出错:', error);
  }
}

verifyUserDetailFile();