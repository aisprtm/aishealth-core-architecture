import React from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuthStore } from '@/stores/useAuthStore';
import { usePermission } from '@/hooks/usePermission';
import { AppPermission } from '@/constants/rbac';

interface ProtectedRouteProps {
  children: React.ReactNode;
  permission?: AppPermission;
  anyPermission?: AppPermission[];
}

export default function ProtectedRoute({ children, permission, anyPermission }: ProtectedRouteProps) {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);
  const { hasPermission } = usePermission();
  const location = useLocation();

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location }} replace />;
  }

  if (permission && !hasPermission(permission)) {
    return <Navigate to="/dashboard" replace />;
  }

  if (anyPermission && anyPermission.length > 0) {
    const hasAny = anyPermission.some((perm) => hasPermission(perm));
    if (!hasAny) {
      return <Navigate to="/dashboard" replace />;
    }
  }

  return <>{children}</>;
}
