// ============================================================================
// @ulk/status-board — JSON Exporter
// Produces JSON output conforming to schemas/dashboard.schema.json
// ============================================================================

/**
 * Export dashboard data as a JSON object matching dashboard.schema.json.
 */
export function exportDashboardJSON(data) {
  const { metrics, root } = data;
  if (!metrics) {
    return {
      version: '1.0.0',
      generatedAt: new Date().toISOString(),
      projects: [],
      summary: {
        totalProjects: 0,
        healthyProjects: 0,
        warningProjects: 0,
        criticalProjects: 0,
        totalTodos: 0,
        completedTodos: 0,
        overallProgress: 0,
      },
    };
  }

  const health =
    metrics.progress >= 80
      ? 'healthy'
      : metrics.progress >= 50
        ? 'warning'
        : 'critical';

  const project = {
    id: slugify(metrics.projectName),
    name: metrics.projectName,
    description: metrics.specStats?.title || '',
    repository: {
      owner: 'izo',
      name: slugify(metrics.projectName),
      url: `https://github.com/izo/${slugify(metrics.projectName)}`,
      defaultBranch: 'main',
    },
    health,
    lastSync: new Date().toISOString(),
    stats: {
      totalTodos: metrics.total,
      completedTodos: metrics.done,
      blockedTodos: metrics.blocked,
      criticalTodos: metrics.byPriority.P0.total - metrics.byPriority.P0.done,
      progress: metrics.progress,
    },
  };

  return {
    version: '1.0.0',
    generatedAt: new Date().toISOString(),
    projects: [project],
    summary: {
      totalProjects: 1,
      healthyProjects: health === 'healthy' ? 1 : 0,
      warningProjects: health === 'warning' ? 1 : 0,
      criticalProjects: health === 'critical' ? 1 : 0,
      totalTodos: metrics.total,
      completedTodos: metrics.done,
      overallProgress: metrics.progress,
    },
  };
}

function slugify(str) {
  return str
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '');
}
