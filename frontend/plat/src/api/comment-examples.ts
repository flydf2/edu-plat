import { commentAPI } from './comment'

/**
 * 评论API使用示例
 * 展示如何使用新的通用对象评论功能
 */

// 示例1: 获取新闻评论
export const getNewsCommentsExample = async (newsId: number) => {
  try {
    const response = await commentAPI.getNewsComments(newsId, {
      page: 1,
      pageSize: 10
    })
    console.log('新闻评论:', response.data)
    return response.data
  } catch (error) {
    console.error('获取新闻评论失败:', error)
    throw error
  }
}

// 示例2: 创建新闻评论
export const createNewsCommentExample = async (newsId: number, content: string, rating: number) => {
  try {
    const response = await commentAPI.createNewsComment(newsId, {
      content,
      rating
    })
    console.log('新闻评论创建成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建新闻评论失败:', error)
    throw error
  }
}

// 示例3: 获取文章评论（带回复）
export const getArticleCommentsWithRepliesExample = async (articleId: number) => {
  try {
    const response = await commentAPI.getUniversalCommentsWithReplies({
      object_type: 'article',
      object_id: articleId,
      page: 1,
      pageSize: 10
    })
    console.log('文章评论（带回复）:', response.data)
    return response.data
  } catch (error) {
    console.error('获取文章评论失败:', error)
    throw error
  }
}

// 示例4: 创建文章评论
export const createArticleCommentExample = async (articleId: number, content: string, rating: number) => {
  try {
    const response = await commentAPI.createArticleComment(articleId, {
      content,
      rating
    })
    console.log('文章评论创建成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建文章评论失败:', error)
    throw error
  }
}

// 示例5: 获取产品评论和评分
export const getProductCommentsAndRatingExample = async (productId: number) => {
  try {
    // 获取评论列表
    const commentsResponse = await commentAPI.getProductComments(productId, {
      page: 1,
      pageSize: 10
    })
    
    // 获取评分统计
    const ratingResponse = await commentAPI.getUniversalRating('product', productId)
    
    console.log('产品评论:', commentsResponse.data)
    console.log('产品评分:', ratingResponse.data)
    
    return {
      comments: commentsResponse.data,
      rating: ratingResponse.data
    }
  } catch (error) {
    console.error('获取产品评论和评分失败:', error)
    throw error
  }
}

// 示例6: 创建产品评论
export const createProductCommentExample = async (productId: number, content: string, rating: number) => {
  try {
    const response = await commentAPI.createProductComment(productId, {
      content,
      rating
    })
    console.log('产品评论创建成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建产品评论失败:', error)
    throw error
  }
}

// 示例7: 向后兼容 - 获取课程评论
export const getCourseCommentsExample = async (courseId: number) => {
  try {
    const response = await commentAPI.getCourseComments(courseId, {
      page: 1,
      pageSize: 10
    })
    console.log('课程评论:', response.data)
    return response.data
  } catch (error) {
    console.error('获取课程评论失败:', error)
    throw error
  }
}

// 示例8: 向后兼容 - 创建课程评论
export const createCourseCommentExample = async (courseId: number, content: string, rating: number) => {
  try {
    const response = await commentAPI.createComment({
      course_id: courseId,
      content,
      rating
    })
    console.log('课程评论创建成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建课程评论失败:', error)
    throw error
  }
}

// 示例9: 通用对象评论查询
export const getUniversalCommentsExample = async (objectType: string, objectId: number) => {
  try {
    const response = await commentAPI.getUniversalComments({
      object_type: objectType,
      object_id: objectId,
      page: 1,
      pageSize: 10
    })
    console.log(`${objectType}评论:`, response.data)
    return response.data
  } catch (error) {
    console.error(`获取${objectType}评论失败:`, error)
    throw error
  }
}

// 示例10: 通用对象评论创建
export const createUniversalCommentExample = async (
  objectType: string, 
  objectId: number, 
  content: string, 
  rating: number
) => {
  try {
    const response = await commentAPI.createUniversalComment({
      object_type: objectType,
      object_id: objectId,
      content,
      rating
    })
    console.log(`${objectType}评论创建成功:`, response.data)
    return response.data
  } catch (error) {
    console.error(`创建${objectType}评论失败:`, error)
    throw error
  }
}

// 使用示例
export const runExamples = async () => {
  console.log('=== 评论API使用示例 ===')
  
  try {
    // 示例：获取新闻评论
    await getNewsCommentsExample(123)
    
    // 示例：创建新闻评论
    await createNewsCommentExample(123, '这篇新闻很有价值', 5.0)
    
    // 示例：获取文章评论
    await getArticleCommentsWithRepliesExample(456)
    
    // 示例：创建文章评论
    await createArticleCommentExample(456, '文章写得很好', 4.5)
    
    // 示例：获取产品评论和评分
    await getProductCommentsAndRatingExample(789)
    
    // 示例：创建产品评论
    await createProductCommentExample(789, '产品质量不错', 4.0)
    
    // 示例：向后兼容 - 课程评论
    await getCourseCommentsExample(101)
    await createCourseCommentExample(101, '课程内容很实用', 4.8)
    
    // 示例：通用对象评论
    await getUniversalCommentsExample('video', 202)
    await createUniversalCommentExample('video', 202, '视频很精彩', 4.7)
    
    console.log('所有示例执行完成！')
  } catch (error) {
    console.error('示例执行失败:', error)
  }
}

// 导出所有示例函数
export default {
  getNewsCommentsExample,
  createNewsCommentExample,
  getArticleCommentsWithRepliesExample,
  createArticleCommentExample,
  getProductCommentsAndRatingExample,
  createProductCommentExample,
  getCourseCommentsExample,
  createCourseCommentExample,
  getUniversalCommentsExample,
  createUniversalCommentExample,
  runExamples
}
