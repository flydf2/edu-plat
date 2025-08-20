import { vi } from 'vitest';
import { config } from '@vue/test-utils';

// Mock console methods to avoid noise in tests
global.console = {
  ...console,
  warn: vi.fn(),
  error: vi.fn(),
  log: vi.fn(),
};

// Mock Element Plus components globally with better templates
config.global.components = {
  'el-button': { 
    template: '<button @click="$emit(\'click\')"><slot /></button>',
    emits: ['click']
  },
  'el-input': { 
    template: '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-select': { 
    template: '<select :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"><slot /></select>',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-option': { 
    template: '<option :value="value"><slot /></option>',
    props: ['value']
  },
  'el-form': { 
    template: '<form><slot /></form>'
  },
  'el-form-item': { 
    template: '<div class="form-item"><slot /></div>'
  },
  'el-card': { 
    template: '<div class="card"><slot /></div>'
  },
  'el-table': { 
    template: '<table><slot /></table>'
  },
  'el-table-column': { 
    template: '<th><slot /></th>'
  },
  'el-pagination': { 
    template: '<div class="pagination"><slot /></div>'
  },
  'el-tag': { 
    template: '<span class="tag"><slot /></span>'
  },
  'el-descriptions': { 
    template: '<div class="descriptions"><slot /></div>'
  },
  'el-descriptions-item': { 
    template: '<div class="descriptions-item"><slot /></div>'
  },
  'el-alert': { 
    template: '<div class="alert"><slot /></div>'
  },
  'el-drawer': { 
    template: '<div class="drawer" v-if="modelValue"><slot /></div>',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-timeline': { 
    template: '<div class="timeline"><slot /></div>'
  },
  'el-timeline-item': { 
    template: '<div class="timeline-item"><slot /></div>'
  },
  'el-skeleton': { 
    template: '<div class="skeleton"><slot /></div>'
  },
  'el-empty': { 
    template: '<div class="empty"><slot /></div>'
  },
  'el-row': { 
    template: '<div class="row"><slot /></div>'
  },
  'el-col': { 
    template: '<div class="col"><slot /></div>'
  },
  'el-button-group': { 
    template: '<div class="button-group"><slot /></div>'
  },
  'el-switch': { 
    template: '<input type="checkbox" :checked="modelValue" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-radio-group': { 
    template: '<div class="radio-group"><slot /></div>'
  },
  'el-radio-button': { 
    template: '<button class="radio-button"><slot /></button>'
  },
  'el-input-number': { 
    template: '<input type="number" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-date-picker': { 
    template: '<input type="text" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
    props: ['modelValue'],
    emits: ['update:modelValue']
  },
  'el-popover': { 
    template: '<div class="popover"><div class="reference" @click="$emit(\'click\')"><slot name="reference" /></div><div v-if="visible" class="content"><slot /></div></div>',
    props: ['visible'],
    emits: ['click']
  },
  'el-icon': { 
    template: '<span class="icon"><slot /></span>'
  },
};

// Mock Element Plus icons
config.global.components['Search'] = { template: '<span>🔍</span>' };
config.global.components['Refresh'] = { template: '<span>🔄</span>' };
config.global.components['Download'] = { template: '<span>⬇️</span>' };
config.global.components['ArrowLeft'] = { template: '<span>⬅️</span>' };
config.global.components['ArrowDown'] = { template: '<span>⬇️</span>' };
config.global.components['ArrowRight'] = { template: '<span>➡️</span>' };
config.global.components['Warning'] = { template: '<span>⚠️</span>' };
config.global.components['ZoomIn'] = { template: '<span>🔍+</span>' };
config.global.components['ZoomOut'] = { template: '<span>🔍-</span>' };
config.global.components['FullScreen'] = { template: '<span>⛶</span>' };
config.global.components['Clock'] = { template: '<span>🕐</span>' };

// Mock ECharts
global.echarts = {
  init: vi.fn(() => ({
    setOption: vi.fn(),
    on: vi.fn(),
    zoom: vi.fn(),
    fitView: vi.fn(),
    dispose: vi.fn(),
    getDom: vi.fn(() => document.createElement('div')),
  })),
};

// Mock IntersectionObserver
global.IntersectionObserver = vi.fn(() => ({
  observe: vi.fn(),
  unobserve: vi.fn(),
  disconnect: vi.fn(),
}));

// Mock ResizeObserver
global.ResizeObserver = vi.fn(() => ({
  observe: vi.fn(),
  unobserve: vi.fn(),
  disconnect: vi.fn(),
}));

// Mock performance API
global.performance = {
  ...performance,
  mark: vi.fn(),
  measure: vi.fn(),
  getEntriesByName: vi.fn(() => []),
  clearMarks: vi.fn(),
  clearMeasures: vi.fn(),
  now: vi.fn(() => Date.now()),
};
