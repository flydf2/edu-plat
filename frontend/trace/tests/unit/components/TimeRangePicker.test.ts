import { describe, it, expect, beforeEach } from 'vitest';
import { mount } from '@vue/test-utils';
import TimeRangePicker from '@/components/TimeRangePicker.vue';

describe('TimeRangePicker', () => {
  let wrapper: any;

  beforeEach(() => {
    wrapper = mount(TimeRangePicker, {
      props: {
        startTime: Date.now() - 3600000, // 1 hour ago
        endTime: Date.now()
      }
    });
  });

  describe('Props', () => {
    it('should accept startTime and endTime props', () => {
      const startTime = Date.now() - 7200000; // 2 hours ago
      const endTime = Date.now() - 3600000; // 1 hour ago
      
      wrapper = mount(TimeRangePicker, {
        props: { startTime, endTime }
      });
      
      expect(wrapper.props('startTime')).toBe(startTime);
      expect(wrapper.props('endTime')).toBe(endTime);
    });

    it('should have default values', () => {
      wrapper = mount(TimeRangePicker);
      
      expect(wrapper.props('startTime')).toBe(0);
      expect(wrapper.props('endTime')).toBe(0);
      expect(wrapper.props('disabled')).toBe(false);
    });

    it('should respect disabled prop', () => {
      wrapper = mount(TimeRangePicker, {
        props: { disabled: true }
      });
      
      expect(wrapper.props('disabled')).toBe(true);
    });
  });

  describe('Display Text', () => {
    it('should show placeholder when no time is set', () => {
      wrapper = mount(TimeRangePicker, {
        props: { startTime: 0, endTime: 0 }
      });
      
      // Check if the input shows the placeholder
      const input = wrapper.find('input');
      expect(input.attributes('placeholder')).toBe('选择时间范围');
    });

    it('should show preset label when time matches preset', () => {
      const now = Date.now();
      const oneHourAgo = now - 3600000;
      
      wrapper = mount(TimeRangePicker, {
        props: { startTime: oneHourAgo, endTime: now }
      });
      
      // The component should display the preset text
      expect(wrapper.vm.displayText).toContain('最近1小时');
    });
  });

  describe('Utility Functions', () => {
    it('should calculate start of day correctly', () => {
      const result = wrapper.vm.getStartOfDay();
      const expected = new Date();
      expected.setHours(0, 0, 0, 0);
      
      expect(result).toBe(expected.getTime());
    });

    it('should calculate end of day correctly', () => {
      const result = wrapper.vm.getEndOfDay();
      const expected = new Date();
      expected.setHours(23, 59, 59, 999);
      
      expect(result).toBe(expected.getTime());
    });

    it('should calculate start of week correctly', () => {
      const result = wrapper.vm.getStartOfWeek();
      const expected = new Date();
      const day = expected.getDay();
      const diff = expected.getDate() - day + (day === 0 ? -6 : 1);
      expected.setDate(diff);
      expected.setHours(0, 0, 0, 0);
      
      expect(result).toBe(expected.getTime());
    });

    it('should calculate start of month correctly', () => {
      const result = wrapper.vm.getStartOfMonth();
      const expected = new Date();
      expected.setDate(1);
      expected.setHours(0, 0, 0, 0);
      
      expect(result).toBe(expected.getTime());
    });
  });

  describe('Reactivity', () => {
    it('should update custom times when props change', async () => {
      const newStartTime = Date.now() - 7200000;
      const newEndTime = Date.now() - 3600000;
      
      await wrapper.setProps({
        startTime: newStartTime,
        endTime: newEndTime
      });
      
      expect(wrapper.vm.customStartTime).toBe(newStartTime);
      expect(wrapper.vm.customEndTime).toBe(newEndTime);
    });
  });
});
