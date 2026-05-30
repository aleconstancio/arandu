export interface ComponentEntry {
  id: string;
  label: string;
}

export interface ComponentCategory {
  label: string;
  items: ComponentEntry[];
}

export const categories: ComponentCategory[] = [
  {
    label: 'Foundation',
    items: [
      { id: 'Button', label: 'Button' },
      { id: 'Card', label: 'Card' },
      { id: 'Input', label: 'Input' },
      { id: 'Spinner', label: 'Spinner' },
      { id: 'Skeleton', label: 'Skeleton' },
      { id: 'Badge', label: 'Badge' },
      { id: 'Progress', label: 'Progress' },
      { id: 'Kbd', label: 'Kbd' },
    ],
  },
  {
    label: 'Forms',
    items: [
      { id: 'Select', label: 'Select' },
      { id: 'Switch', label: 'Switch' },
      { id: 'Checkbox', label: 'Checkbox' },
      { id: 'Label', label: 'Label' },
      { id: 'Form', label: 'Form' },
    ],
  },
  {
    label: 'Feedback',
    items: [
      { id: 'Alert', label: 'Alert' },
      { id: 'StatusChip', label: 'StatusChip' },
      { id: 'MetricCard', label: 'MetricCard' },
      { id: 'EmptyState', label: 'EmptyState' },
      { id: 'ErrorBoundary', label: 'ErrorBoundary' },
      { id: 'PageLoading', label: 'PageLoading' },
      { id: 'Suspense', label: 'Suspense' },
    ],
  },
  {
    label: 'Overlays',
    items: [
      { id: 'Dialog', label: 'Dialog' },
      { id: 'Tooltip', label: 'Tooltip' },
      { id: 'DropdownMenu', label: 'DropdownMenu' },
      { id: 'Omnibar', label: 'Omnibar' },
    ],
  },
  {
    label: 'Data & Navigation',
    items: [
      { id: 'DataTable', label: 'DataTable' },
      { id: 'Pagination', label: 'Pagination' },
      { id: 'Tabs', label: 'Tabs' },
      { id: 'SectionHeader', label: 'SectionHeader' },
    ],
  },
  {
    label: 'Composables',
    items: [
      { id: 'createQuery', label: 'createQuery' },
      { id: 'createMutation', label: 'createMutation' },
      { id: 'createForm', label: 'createForm' },
      { id: 'createI18n', label: 'createI18n' },
      { id: 'queryCache', label: 'queryCache' },
    ],
  },
  {
    label: 'Layout',
    items: [
      { id: 'DashboardShell', label: 'DashboardShell' },
      { id: 'Sidebar', label: 'Sidebar' },
      { id: 'AuthGuard', label: 'AuthGuard' },
      { id: 'ThemeToggle', label: 'ThemeToggle' },
    ],
  },
];
