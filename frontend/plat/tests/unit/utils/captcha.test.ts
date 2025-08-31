import { authAPI, type CaptchaResult } from '../../../src/api/auth'
import { describe, it, expect, vi } from 'vitest'
import axios from 'axios'
import type { Mock } from 'vitest'

// 模拟axios请求
vi.mock('axios')

const mockCaptchaResponse = {
  captcha_id: 'KiSwesdcM4lpROeHVYN7',
  image_base64: 'iVBORw0KGgoAAAANSUhEUgAAAMgAAABQCAMAAABrs8qCAAAAP1BMVEUAAAA2PWAaIURES25lbI8BCCs2PWCUm758g6ZeZYgrMlUNFDc1PF9dZId1fJ8hKEtKUXR0e54CCSw6QWRhaIubZQ4CAAAAAXRSTlMAQObYZgAAA69JREFUeJzsWomO2jAQ9YAIh5AQ/P/HVi04njMeHyEuylupXSIf782VsZewY0cel8tlawpdcLn8iJJdyHD4FR07duzYAMetCXTC8TiQEmiZPIYOeP80KTn3o1OHt4R/aFnmfN5SySyhXcgXPALil/iZIbtOm1KCw+HgHvveOBIUKUA15Fm2+wzhcPAr4fbmRPwS4oTQT4lLCGIIihw0qiha3nOhT4DlhETiAQyPIC3F5Tat2agiZHIkboJ2A16XUk7MgkvgKwvX67VsWbZHwKmLdw6RecAfqqTMRljWUaUEAvFEwDbDWyYt8+BQpSbnFI+QTyshVhUBhKnjoYHEOppXruTvlGmayoUQsgHEIyGE25q4h3gxanIX4s/cabKU5CbPP5GFqiTyoXWJ8Yy2AC0kPUrAFJKbzDwiI0pEHuUl4mxeBkWYs6K9B9UIwVSVCNNfbTyZ8KekgSwpom2R0TRNxa+Vz6pUR9KIRuqHNVAaFNTAp39F5i2RmiO8REk0V+Bb0HWOR02J0CE88llKeCQjxCEXT+DJgK3A1tGF8NhLIkTXBaUUP4McWqgEQkRyVIVwQoS6UbGA/OeixxwIeLvYw/LNYG6rHTmSDfXGUxPJrbQiECultiLw8pmiwLNRbkBbU5vogkwD1BrJiYEXLdusKkvaSHc5ZiAx7DWr5xAQC+K3vWpVXSA52rQ7hIlJVU+rzbilpQ5JNUh7Laok6Rmt48VCKqZWoRC9VuKA32LqNIm1POIBcZos+GqrYrcZJEc8HukYfZQqyXHQj9ROS3s8sk4eWWVAKvFdMTg80jX8tBwRm0Hx5mbBE4NKCWfXtExIL9XB15g6X+xr1APbhECaYp8/vJm0Asx3BkoKV7z43VaF+/3u2F2lCdYxxVyp+S88Nu53h5KcR5YcMo9Jl2KrwCPEIgDGXZAYQ4+I68AlxNg/NsuLdsZXjKsmukuHyoD0zvEZzwLhkW2hMYhxgu/oFMmVl77rQPNIOgaILFDOBNuIkDcDkglvHgHfJQ4CERxKbBB/fKkulYPePOmH2/g0wFhZgIGNjG9YgnxGPDIeIIjbeH71EivWQiM2BLBL5pjiLqlc+3a79SW7CPrXTnLoaMyH221RyalyWRu67dtDaVnI6dRdCb6H6olve6TkGzVl6JgjL8+gtXR0xOvlUvIf4Fd07LDx3JpAJzyfP6Pkm5tt+2XZfjiff0TJLmQ4dNNR1xk8Ho8+23fD61Wj5PEYTskuZDQhX8iRPwEAAP//p4IPeUG0B7AAAAAASUVORK5CYII='
}

describe('Captcha API', () => {
  it('should fetch captcha successfully', async () => {
    // 模拟axios.get返回值，包含response.data
    (axios.get as Mock).mockResolvedValueOnce({ data: mockCaptchaResponse })

    // 调用getCaptcha函数
    const result = (await authAPI.getCaptcha()) as unknown as CaptchaResult

    // 验证结果
    expect(result).toEqual(mockCaptchaResponse)
    expect(result).toHaveProperty('captcha_id')
    expect(result).toHaveProperty('image_base64')
    expect(result.captcha_id).toBe('KiSwesdcM4lpROeHVYN7')
    expect(result.image_base64).not.toBe('')
  })

  it('should handle captcha response without code field', async () => {
    // 模拟axios.get返回值，包含response.data（没有code字段）
    (axios.get as Mock).mockResolvedValueOnce({ data: mockCaptchaResponse })

    // 调用getCaptcha函数
    const result = (await authAPI.getCaptcha()) as unknown as CaptchaResult

    // 验证结果
    expect(result).toEqual(mockCaptchaResponse)
    expect('code' in result).toBe(false)
  })
})