package unit

/**
测试方法
1、mysql 是否正常链接到数据库
2、mysql 能否获取到数据表数据
3、redis 是否正常链接到数据库
4、redis 能否获取到数据表数据
5、redis 能否存储数据
6、redis 能否获取数据
7、redis 能否删除数据
8、测试方法 StoreCaptcha 能否存储验证码
9、测试方法 VerifyCaptcha 能否验证验证码
**/
/**
func (r *authRepository) StoreCaptcha(ctx context.Context, captchaId string, captchaCode string, expiresAt time.Time) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 存储验证码到Redis，设置过期时间
	expiration := time.Until(expiresAt)
	if err := r.redis.Set(ctx, "captcha:"+captchaId, captchaCode, expiration); err != nil {
		log.Error("Failed to store captcha in Redis", zap.Error(err))
		return err
	}

	return nil
}
**/
