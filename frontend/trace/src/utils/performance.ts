/**
 * 性能优化工具函数
 */

// 防抖函数
export function debounce<T extends (...args: any[]) => any>(
  func: T,
  wait: number,
  immediate = false
): (...args: Parameters<T>) => void {
  let timeout: number | null = null;
  
  return function executedFunction(...args: Parameters<T>) {
    const later = () => {
      timeout = null;
      if (!immediate) func(...args);
    };
    
    const callNow = immediate && !timeout;
    
    if (timeout) clearTimeout(timeout);
    timeout = setTimeout(later, wait);
    
    if (callNow) func(...args);
  };
}

// 节流函数
export function throttle<T extends (...args: any[]) => any>(
  func: T,
  limit: number
): (...args: Parameters<T>) => void {
  let inThrottle: boolean;
  
  return function(this: any, ...args: Parameters<T>) {
    if (!inThrottle) {
      func.apply(this, args);
      inThrottle = true;
      setTimeout(() => inThrottle = false, limit);
    }
  };
}

// 虚拟滚动类
export class VirtualScroller<T> {
  private items: T[] = [];
  private itemHeight: number = 50;
  private containerHeight: number = 0;
  private scrollTop: number = 0;
  private visibleItems: T[] = [];
  private startIndex: number = 0;
  private endIndex: number = 0;
  
  constructor(
    items: T[],
    itemHeight: number,
    containerHeight: number
  ) {
    this.items = items;
    this.itemHeight = itemHeight;
    this.containerHeight = containerHeight;
    this.updateVisibleItems();
  }
  
  setItems(items: T[]) {
    this.items = items;
    this.updateVisibleItems();
  }
  
  setContainerHeight(height: number) {
    this.containerHeight = height;
    this.updateVisibleItems();
  }
  
  onScroll(scrollTop: number) {
    this.scrollTop = scrollTop;
    this.updateVisibleItems();
  }
  
  private updateVisibleItems() {
    const visibleCount = Math.ceil(this.containerHeight / this.itemHeight);
    this.startIndex = Math.floor(this.scrollTop / this.itemHeight);
    this.endIndex = Math.min(this.startIndex + visibleCount + 1, this.items.length);
    
    this.visibleItems = this.items.slice(this.startIndex, this.endIndex);
  }
  
  getVisibleItems() {
    return this.visibleItems;
  }
  
  getStartIndex() {
    return this.startIndex;
  }
  
  getEndIndex() {
    return this.endIndex;
  }
  
  getTotalHeight() {
    return this.items.length * this.itemHeight;
  }
  
  getOffsetY() {
    return this.startIndex * this.itemHeight;
  }
}

// 大数据量图表渲染优化
export class ChartOptimizer {
  private static instance: ChartOptimizer;
  private renderQueue: Array<() => void> = [];
  private isRendering = false;
  
  static getInstance(): ChartOptimizer {
    if (!ChartOptimizer.instance) {
      ChartOptimizer.instance = new ChartOptimizer();
    }
    return ChartOptimizer.instance;
  }
  
  // 批量渲染优化
  batchRender(renderFunction: () => void) {
    this.renderQueue.push(renderFunction);
    
    if (!this.isRendering) {
      this.processQueue();
    }
  }
  
  private async processQueue() {
    this.isRendering = true;
    
    while (this.renderQueue.length > 0) {
      const batch = this.renderQueue.splice(0, 10); // 每次处理10个
      
      // 使用 requestAnimationFrame 确保在下一帧渲染
      await new Promise(resolve => {
        requestAnimationFrame(() => {
          batch.forEach(fn => fn());
          resolve(undefined);
        });
      });
      
      // 给浏览器一些时间处理其他任务
      if (this.renderQueue.length > 0) {
        await new Promise(resolve => setTimeout(resolve, 16)); // 约60fps
      }
    }
    
    this.isRendering = false;
  }
  
  // 数据采样优化
  static sampleData<T>(data: T[], maxPoints: number): T[] {
    if (data.length <= maxPoints) {
      return data;
    }
    
    const step = Math.ceil(data.length / maxPoints);
    const sampled: T[] = [];
    
    for (let i = 0; i < data.length; i += step) {
      sampled.push(data[i]);
    }
    
    // 确保包含最后一个点
    if (sampled[sampled.length - 1] !== data[data.length - 1]) {
      sampled.push(data[data.length - 1]);
    }
    
    return sampled;
  }
  
  // 内存管理
  static cleanupChart(chart: any) {
    if (chart && typeof chart.dispose === 'function') {
      chart.dispose();
    }
    
    // 清理DOM引用
    if (chart && chart.getDom) {
      const dom = chart.getDom();
      if (dom && dom.parentNode) {
        dom.parentNode.removeChild(dom);
      }
    }
  }
}

// 图片懒加载
export class LazyLoader {
  private static observer: IntersectionObserver | null = null;
  private static elements = new Map<Element, string>();
  
  static init() {
    if (typeof IntersectionObserver === 'undefined') {
      // 降级处理
      this.loadAll();
      return;
    }
    
    this.observer = new IntersectionObserver((entries) => {
      entries.forEach(entry => {
        if (entry.isIntersecting) {
          const element = entry.target;
          const src = this.elements.get(element);
          if (src) {
            this.loadImage(element as HTMLImageElement, src);
            this.elements.delete(element);
            this.observer?.unobserve(element);
          }
        }
      });
    });
  }
  
  static observe(element: Element, src: string) {
    if (this.observer) {
      this.elements.set(element, src);
      this.observer.observe(element);
    } else {
      // 降级处理
      this.loadImage(element as HTMLImageElement, src);
    }
  }
  
  private static loadImage(img: HTMLImageElement, src: string) {
    img.src = src;
    img.classList.remove('lazy');
  }
  
  private static loadAll() {
    this.elements.forEach((src, element) => {
      this.loadImage(element as HTMLImageElement, src);
    });
    this.elements.clear();
  }
  
  static destroy() {
    if (this.observer) {
      this.observer.disconnect();
      this.observer = null;
    }
    this.elements.clear();
  }
}

// 缓存管理
export class CacheManager<K, V> {
  private cache = new Map<K, V>();
  private maxSize: number;
  private ttl: number;
  private timestamps = new Map<K, number>();
  
  constructor(maxSize = 100, ttl = 5 * 60 * 1000) { // 默认5分钟TTL
    this.maxSize = maxSize;
    this.ttl = ttl;
  }
  
  set(key: K, value: V): void {
    // 检查缓存大小
    if (this.cache.size >= this.maxSize) {
      this.evictOldest();
    }
    
    this.cache.set(key, value);
    this.timestamps.set(key, Date.now());
  }
  
  get(key: K): V | undefined {
    const timestamp = this.timestamps.get(key);
    if (timestamp && Date.now() - timestamp > this.ttl) {
      // 过期，删除
      this.delete(key);
      return undefined;
    }
    
    return this.cache.get(key);
  }
  
  has(key: K): boolean {
    return this.cache.has(key) && !this.isExpired(key);
  }
  
  delete(key: K): boolean {
    this.timestamps.delete(key);
    return this.cache.delete(key);
  }
  
  clear(): void {
    this.cache.clear();
    this.timestamps.clear();
  }
  
  private isExpired(key: K): boolean {
    const timestamp = this.timestamps.get(key);
    return timestamp ? Date.now() - timestamp > this.ttl : true;
  }
  
  private evictOldest(): void {
    let oldestKey: K | undefined;
    let oldestTime = Date.now();
    
    for (const [key, timestamp] of this.timestamps) {
      if (timestamp < oldestTime) {
        oldestTime = timestamp;
        oldestKey = key;
      }
    }
    
    if (oldestKey) {
      this.delete(oldestKey);
    }
  }
  
  get size(): number {
    return this.cache.size;
  }
}

// 性能监控
export class PerformanceMonitor {
  private static marks = new Map<string, number>();
  private static measures = new Map<string, number[]>();
  
  static mark(name: string): void {
    if (typeof performance !== 'undefined' && performance.mark) {
      performance.mark(name);
      this.marks.set(name, performance.now());
    }
  }
  
  static measure(name: string, startMark: string, endMark: string): void {
    if (typeof performance !== 'undefined' && performance.measure) {
      try {
        performance.measure(name, startMark, endMark);
        const measure = performance.getEntriesByName(name)[0];
        if (measure) {
          if (!this.measures.has(name)) {
            this.measures.set(name, []);
          }
          this.measures.get(name)!.push(measure.duration);
        }
      } catch (error) {
        console.warn('Performance measure failed:', error);
      }
    }
  }
  
  static getAverageMeasure(name: string): number {
    const measures = this.measures.get(name);
    if (!measures || measures.length === 0) return 0;
    
    const sum = measures.reduce((acc, val) => acc + val, 0);
    return sum / measures.length;
  }
  
  static clear(): void {
    this.marks.clear();
    this.measures.clear();
    
    if (typeof performance !== 'undefined' && performance.clearMarks) {
      performance.clearMarks();
    }
    if (typeof performance !== 'undefined' && performance.clearMeasures) {
      performance.clearMeasures();
    }
  }
}
