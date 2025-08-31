/**
 * 视频预览功能测试工具
 */

export class VideoPreviewTester {
  private stream: MediaStream | null = null;
  private videoElement: HTMLVideoElement | null = null;

  /**
   * 测试获取摄像头权限
   */
  async testCameraPermission(): Promise<boolean> {
    try {
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
        console.error('浏览器不支持mediaDevices API');
        return false;
      }

      // 尝试获取摄像头权限
      this.stream = await navigator.mediaDevices.getUserMedia({ video: true });
      console.log('成功获取摄像头权限');
      return true;
    } catch (error) {
      console.error('获取摄像头权限失败:', error);
      return false;
    }
  }

  /**
   * 测试视频预览显示
   */
  async testVideoPreview(videoElement: HTMLVideoElement): Promise<boolean> {
    try {
      if (!this.stream) {
        const permissionGranted = await this.testCameraPermission();
        if (!permissionGranted) {
          return false;
        }
      }

      if (!this.stream) {
        console.error('没有可用的媒体流');
        return false;
      }

      // 设置视频元素的源
      videoElement.srcObject = this.stream;
      this.videoElement = videoElement;

      console.log('视频预览设置成功');
      return true;
    } catch (error) {
      console.error('视频预览测试失败:', error);
      return false;
    }
  }

  /**
   * 停止视频预览
   */
  stopPreview(): void {
    if (this.stream) {
      this.stream.getTracks().forEach(track => track.stop());
      this.stream = null;
    }

    if (this.videoElement) {
      this.videoElement.srcObject = null;
      this.videoElement = null;
    }

    console.log('视频预览已停止');
  }

  /**
   * 获取当前媒体流状态
   */
  getStreamStatus(): { hasStream: boolean; activeTracks: number } {
    return {
      hasStream: !!this.stream,
      activeTracks: this.stream ? this.stream.getTracks().length : 0
    };
  }
}

// 导出单例实例
export const videoPreviewTester = new VideoPreviewTester();