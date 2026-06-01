import { createAuth } from './createAuth.svelte';

export function hasRole(role: string): boolean {
  const auth = createAuth();
  return auth.roles.includes(role);
}

export function hasAnyRole(roles: string[]): boolean {
  const auth = createAuth();
  return roles.some(r => auth.roles.includes(r));
}

export function hasPermission(permission: string): boolean {
  const auth = createAuth();
  return auth.permissions.includes(permission) || auth.permissions.includes('*');
}
