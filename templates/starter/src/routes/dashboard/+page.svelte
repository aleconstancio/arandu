<script lang="ts">
  import { Card, SectionHeader, MetricCard } from '@thoth/ui';
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Dashboard' })}

  <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
    <MetricCard label="Users" value="0" detail="No data yet" variant="default" />
    <MetricCard label="Active" value="0" detail="No data yet" variant="success" />
    <MetricCard label="Alerts" value="0" detail="All clear" variant="info" />
  </div>

  <Card variant="glass" class="p-6">
    <h2 class="text-lg font-semibold mb-2">Getting Started</h2>
    <p class="text-sm text-muted-foreground">
      Your dashboard is ready. Start building by adding components from @thoth/ui.
    </p>
  </Card>
</div>
