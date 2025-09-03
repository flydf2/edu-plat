/**
 * FullCalendar v5 类型声明文件
 * 解决Vue3中FullCalendar的TypeScript支持问题
 */

declare module '@fullcalendar/vue3' {
  import { DefineComponent } from 'vue';
  const FullCalendar: DefineComponent<any, any, any>;
  export default FullCalendar;
}

declare module '@fullcalendar/daygrid' {
  const dayGridPlugin: any;
  export default dayGridPlugin;
}

declare module '@fullcalendar/timegrid' {
  const timeGridPlugin: any;
  export default timeGridPlugin;
}

declare module '@fullcalendar/interaction' {
  const interactionPlugin: any;
  export default interactionPlugin;
}

declare module '@fullcalendar/core' {
  export class Calendar {
    constructor(element: HTMLElement, options?: any);
    render(): void;
    destroy(): void;
    getApi(): CalendarApi;
    [key: string]: any;
  }
  
  export interface EventInput {
    id?: string | number;
    title?: string;
    start?: string | Date;
    end?: string | Date;
    allDay?: boolean;
    backgroundColor?: string;
    borderColor?: string;
    textColor?: string;
    [key: string]: any;
  }
  
  export interface CalendarApi {
    changeView(viewName: string): void;
    updateSize(): void;
    destroy(): void;
    unselect(): void;
    [key: string]: any;
  }
}
