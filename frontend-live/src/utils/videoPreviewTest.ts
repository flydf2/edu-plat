/**
 * 视频预览功能测试工具
 * 用于验证摄像头权限和视频流显示功能
 */

export class VideoPreviewTest {
  private stream: MediaStream | null = null;
  private videoElement: HTMLVideoElement | null = null;

  /**
   * 测试浏览器对媒体设备API的支持
   */
  testBrowserSupport(): { 
    mediaDevicesSupported: boolean; 
    getUserMediaSupported: boolean;
    permissionsSupported: boolean;
  } {
    const mediaDevicesSupported = !!navigator.mediaDevices;
    const getUserMediaSupported = !!(
      navigator.mediaDevices && 
      typeof navigator.mediaDevices.getUserMedia === 'function'
    );
    const permissionsSupported = !!navigator.permissions;

    return {
      mediaDevicesSupported,
      getUserMediaSupported,
      permissionsSupported
    };
  }

  /**
   * 检查摄像头权限状态
   */
  async checkCameraPermission(): Promise<PermissionState | 'unsupported' | 'error'> {
    try {
      if (!navigator.permissions) {
        return 'unsupported';
      }
      
      const permissionStatus = await navigator.permissions.query({ name: 'camera' as PermissionName });
      return permissionStatus.state;
    } catch (error) {
      console.error('检查摄像头权限时出错:', error);
      return 'error';
    }
  }

  /**
   * 请求摄像头权限并获取媒体流
   */
  async requestCameraAccess(): Promise<{ success: boolean; error?: string }> {
    try {
      // 检查浏览器支持
      const support = this.testBrowserSupport();
      if (!support.mediaDevicesSupported || !support.getUserMediaSupported) {
        return { 
          success: false, 
          error: '浏览器不支持媒体设备API，请使用现代浏览器' 
        };
      }

      // 请求摄像头权限
      this.stream = await navigator.mediaDevices.getUserMedia({ 
        video: { 
          width: { ideal: 1280 },
          height: { ideal: 720 },
          frameRate: { ideal: 30 }
        }, 
        audio: false 
      });

      return { success: true };
    } catch (error: any) {
      console.error('请求摄像头权限失败:', error);
      
      let errorMessage = '未知错误';
      if (error.name === 'NotAllowedError') {
        errorMessage = '用户拒绝了摄像头访问权限';
      } else if (error.name === 'NotFoundError') {
        errorMessage = '未找到摄像头设备';
      } else if (error.name === 'NotReadableError') {
        errorMessage = '摄像头设备不可读，可能被其他应用占用';
      } else if (error.name === 'OverconstrainedError') {
        errorMessage = '请求的视频参数不支持';
      } else if (error.name === 'SecurityError') {
        errorMessage = '安全错误，请确保在HTTPS环境下访问';
      }
      
      return { success: false, error: errorMessage };
    }
  }

  /**
   * 在指定的video元素中显示视频预览
   */
  async displayPreview(videoElement: HTMLVideoElement): Promise<{ success: boolean; error?: string }> {
    try {
      if (!this.stream) {
        const accessResult = await this.requestCameraAccess();
        if (!accessResult.success) {
          return accessResult;
        }
      }

      if (!this.stream) {
        return { success: false, error: '无法获取媒体流' };
      }

      // 设置视频元素的源
      videoElement.srcObject = this.stream;
      this.videoElement = videoElement;

      return { success: true };
    } catch (error: any) {
      console.error('显示视频预览失败:', error);
      return { success: false, error: error.message || '显示视频预览失败' };
    }
  }

  /**
   * 停止视频预览并释放资源
   */
  stopPreview(): void {
    try {
      if (this.stream) {
        this.stream.getTracks().forEach(track => {
          track.stop();
        });
        this.stream = null;
      }

      if (this.videoElement) {
        this.videoElement.srcObject = null;
        this.videoElement = null;
      }
    } catch (error) {
      console.error('停止视频预览时出错:', error);
    }
  }

  /**
   * 获取当前摄像头设备列表
   */
  async getCameraDevices(): Promise<MediaDeviceInfo[]> {
    try {
      if (!navigator.mediaDevices?.enumerateDevices) {
        return [];
      }

      const devices = await navigator.mediaDevices.enumerateDevices();
      return devices.filter(device => device.kind === 'videoinput');
    } catch (error) {
      console.error('获取摄像头设备列表失败:', error);
      return [];
    }
  }
}

// 导出单例实例
export const videoPreviewTest = new VideoPreviewTest();