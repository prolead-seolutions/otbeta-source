import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { CdiSessionService } from '../../core/application/facades/cdi-session.service';

export const apiAuthInterceptor: HttpInterceptorFn = (req, next) => {
  const session = inject(CdiSessionService);
  const router = inject(Router);

  let headers = req.headers
    .set('X-CDI-Actor', session.actor())
    .set('X-CDI-Role', session.role());

  const token = session.bearerToken();
  if (token) {
    headers = headers.set('Authorization', `Bearer ${token}`);
  }

  return next(req.clone({ headers })).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status === 401 && !req.url.includes('/auth/dev-token') && !req.url.includes('/auth/login')) {
        session.logout();
        router.navigate(['/login']);
      }
      return throwError(() => err);
    })
  );
};
