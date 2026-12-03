import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { GalatBatas } from "@/components/ui/GalatBatas";
import { ToastProvider } from "@/components/ui/Toast";
import { AuthProvider } from "@/features/auth/authContext";
import { ApiError } from "@/lib/api/errors";

function buatQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        retry(failureCount, error) {
          if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
            return false;
          }
          return failureCount < 1;
        },
      },
    },
  });
}

export function AppProviders({ children }: { children: ReactNode }) {
  const [queryClient] = useState(buatQueryClient);

  return (
    <GalatBatas>
      <QueryClientProvider client={queryClient}>
        <ToastProvider>
          <AuthProvider lewatiRefreshAwal={false} onKeluar={() => queryClient.clear()}>
            {children}
          </AuthProvider>
        </ToastProvider>
      </QueryClientProvider>
    </GalatBatas>
  );
}
