package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"strings"
)

func testOptimizedParser() {
	fmt.Println("🧪 测试优化后的解析器...")
	fmt.Println("==================================")

	// 读取HTML文件
	htmlFile := "data/info.html"
	htmlContent, err := ioutil.ReadFile(htmlFile)
	if err != nil {
		log.Fatalf("❌ 无法读取HTML文件: %v", err)
	}

	html := string(htmlContent)
	fmt.Printf("📄 成功读取HTML文件，大小: %d 字节\n", len(html))

	// 测试优化后的解析函数
	fmt.Println("\n🔍 开始测试解析结果:")
	fmt.Println("----------------------------------")

	// 基本信息
	name := extractNameOptimized(html)
	gender := extractGenderOptimized(html)
	teacherID := extractTeacherIDOptimized(html)
	province := extractProvinceOptimized(html)
	birthYear := extractBirthYearOptimized(html)
	university := extractUniversityOptimized(html)
	education := extractEducationOptimized(html)
	major := extractMajorOptimized(html)
	address := extractAddressOptimized(html)
	lastLoginTime := extractLastLoginTimeOptimized(html)
	certification := extractCertificationOptimized(html)
	registerTime := extractRegisterTimeOptimized(html)

	// 教学信息
	selfDescription := extractSelfDescriptionOptimized(html)
	teachingAreas := extractTeachingAreasOptimized(html)
	teachingMethods := extractTeachingMethodsOptimized(html)
	detailedDesc := extractDetailedDescOptimized(html)
	certificates := extractCertificatesOptimized(html)
	teachingResume := extractTeachingResumeOptimized(html)
	teachingSubjects := extractTeachingSubjectsOptimized(html)
	teachingExperience := extractTeachingExperienceOptimized(html)
	title := extractTitleOptimized(html)
	achievements := extractAchievementsOptimized(html)
	academicPapers := extractAcademicPapersOptimized(html)
	teachingMethod := extractTeachingMethodOptimized(html)
	successCases := extractSuccessCasesOptimized(html)
	networkTeaching := extractNetworkTeachingOptimized(html)

	// 其他信息
	salary := extractSalaryOptimized(html)
	location := extractLocationOptimized(html)
	subjects := extractSubjectsOptimized(html)

	// 显示解析结果
	fmt.Printf("👤 姓名: %s\n", name)
	fmt.Printf("🚻 性别: %s\n", gender)
	fmt.Printf("🆔 教员编号: %s\n", teacherID)
	fmt.Printf("🌍 来自省份: %s\n", province)
	fmt.Printf("📅 出生年月: %s\n", birthYear)
	fmt.Printf("🎓 高校: %s\n", university)
	fmt.Printf("📚 学历: %s\n", education)
	fmt.Printf("🔬 专业: %s\n", major)
	fmt.Printf("🏠 住址: %s\n", address)
	fmt.Printf("⏰ 最近登陆时间: %s\n", lastLoginTime)
	fmt.Printf("✅ 认证情况: %s\n", certification)
	fmt.Printf("📝 注册时间: %s\n", registerTime)

	fmt.Println("\n📖 教学信息:")
	fmt.Printf("   📝 自我描述: %s\n", truncateString(selfDescription, 100))
	fmt.Printf("   🗺️  可授课区域: %s\n", teachingAreas)
	fmt.Printf("   🎯 可辅导方式: %s\n", teachingMethods)
	fmt.Printf("   📋 详细描述: %s\n", truncateString(detailedDesc, 100))
	fmt.Printf("   🏆 所获证书: %s\n", certificates)
	fmt.Printf("   📚 家教简历: %s\n", truncateString(teachingResume, 100))
	fmt.Printf("   📖 可教授科目: %s\n", truncateString(teachingSubjects, 100))
	fmt.Printf("   ⏳ 教学经验: %s\n", teachingExperience)
	fmt.Printf("   🎖️  职称: %s\n", title)
	fmt.Printf("   🏅 教学成果: %s\n", achievements)
	fmt.Printf("   📄 学术论文: %s\n", academicPapers)
	fmt.Printf("   🎯 教学方法: %s\n", teachingMethod)
	fmt.Printf("   💡 成功案例: %s\n", truncateString(successCases, 100))
	fmt.Printf("   🌐 网络教学: %s\n", networkTeaching)

	fmt.Println("\n💰 其他信息:")
	fmt.Printf("   💰 薪水要求: %s\n", salary)
	fmt.Printf("   📍 授课地点: %s\n", location)
	fmt.Printf("   📚 教授科目: %s\n", subjects)

	// 统计解析成功率
	totalFields := 32
	parsedFields := 0
	fields := []string{name, gender, teacherID, province, birthYear, university, education, major, address, lastLoginTime, certification, registerTime, selfDescription, teachingAreas, teachingMethods, detailedDesc, certificates, teachingResume, teachingSubjects, teachingExperience, title, achievements, academicPapers, teachingMethod, successCases, networkTeaching, salary, location, subjects}

	for _, field := range fields {
		if strings.TrimSpace(field) != "" {
			parsedFields++
		}
	}

	successRate := float64(parsedFields) / float64(totalFields) * 100
	fmt.Printf("\n📊 解析统计:\n")
	fmt.Printf("   ✅ 成功解析字段: %d/%d\n", parsedFields, totalFields)
	fmt.Printf("   📈 解析成功率: %.2f%%\n", successRate)

	if successRate > 80 {
		fmt.Println("🎉 解析效果优秀！")
	} else if successRate > 60 {
		fmt.Println("👍 解析效果良好！")
	} else if successRate > 40 {
		fmt.Println("⚠️  解析效果一般，需要进一步优化")
	} else {
		fmt.Println("❌ 解析效果较差，需要大幅优化")
	}

	fmt.Println("\n🔍 建议:")
	if university == "" {
		fmt.Println("   - 高校信息提取失败，需要优化DOM解析")
	}
	if major == "" {
		fmt.Println("   - 专业信息提取失败，需要优化DOM解析")
	}
	if salary == "" {
		fmt.Println("   - 薪水信息提取失败，需要优化DOM解析")
	}
	if location == "" {
		fmt.Println("   - 地点信息提取失败，需要优化DOM解析")
	}

	fmt.Println("\n✨ 测试完成！")
}


