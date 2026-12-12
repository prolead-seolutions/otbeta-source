import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { CdiSessionService, CdiUserRole } from '../facades/cdi-session.service';
import { CdiWorkbenchFacade } from '../facades/cdi-workbench.facade';

export const authGuard: CanActivateFn = (_route, state) => {
  const session = inject(CdiSessionService);
  const router = inject(Router);

  if (session.isAuthenticated()) {
    return true;
  }

  return router.createUrlTree(['/login'], {
    queryParams: { returnUrl: state.url }
  });
};

export const roleGuard: CanActivateFn = (route) => {
  const session = inject(CdiSessionService);
  const facade = inject(CdiWorkbenchFacade);
  const router = inject(Router);

  const allowedRoles = route.data?.['roles'] as CdiUserRole[] | undefined;
  if (!allowedRoles || allowedRoles.length === 0) {
    return true;
  }

  if (allowedRoles.includes(session.role())) {
    return true;
  }

  facade.errorMessage.set(`Access denied for role ${session.role()} on this page.`);
  return router.createUrlTree(['/dashboard']);
};
