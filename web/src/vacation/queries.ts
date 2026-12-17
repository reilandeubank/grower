import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError, unwrap, type Vacation, type VacationInput, type VacationReturn } from "../api/client";
import { plantsKey, todayKey } from "../api/keys";

export const vacationKey = ["vacation"] as const;

/** The household's trip, or null when none is set. Its status follows the user's today. */
export function useVacation() {
  return useQuery({
    queryKey: vacationKey,
    queryFn: async () => unwrap(await api.GET("/vacation")).vacation,
  });
}

/** Sets the trip, replacing any other. */
export function useSetVacation() {
  const queryClient = useQueryClient();
  return useMutation<Vacation, Error, VacationInput>({
    mutationFn: async (body) => unwrap(await api.PUT("/vacation", { body })),
    onSuccess: (vacation) => queryClient.setQueryData(vacationKey, vacation),
  });
}

/** Cancels the trip without logging anything. */
export function useCancelVacation() {
  const queryClient = useQueryClient();
  return useMutation<void, Error, void>({
    mutationFn: async () => {
      const { response, error } = await api.DELETE("/vacation");
      if (!response.ok) throw new ApiError(response.status, error);
    },
    onSuccess: () => queryClient.setQueryData(vacationKey, null),
  });
}

/** Logs the care the plants had while away and ends the trip; returns how many tasks it logged. */
export function useReturnFromVacation() {
  const queryClient = useQueryClient();
  return useMutation<number, Error, VacationReturn>({
    mutationFn: async (body) => unwrap(await api.POST("/vacation/return", { body })).logged,
    onSuccess: () => {
      queryClient.setQueryData(vacationKey, null);
      return Promise.all([todayKey, plantsKey].map((queryKey) => queryClient.invalidateQueries({ queryKey })));
    },
  });
}
