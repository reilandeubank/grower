import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError, unwrap, type Vacation, type VacationReturn } from "../api/client";
import { plantsKey, todayKey } from "../api/keys";

export const vacationKey = ["vacation"] as const;

/** The household's trip, or null when none is set. */
export function useVacation() {
  return useQuery({
    queryKey: vacationKey,
    queryFn: async () => unwrap(await api.GET("/vacation")).vacation,
  });
}

/** Sets the trip, replacing any other. */
export function useSetVacation() {
  const queryClient = useQueryClient();
  return useMutation<Vacation, Error, Vacation>({
    mutationFn: async (body) => unwrap(await api.PUT("/vacation", { body })),
    onSuccess: (vacation) => queryClient.setQueryData(vacationKey, vacation),
  });
}

/** Logs the care the plants had while away and ends the trip. "nothing" also cancels one. */
export function useReturnFromVacation() {
  const queryClient = useQueryClient();
  return useMutation<void, Error, VacationReturn>({
    mutationFn: async (body) => {
      const { response, error } = await api.POST("/vacation/return", { body });
      if (!response.ok) throw new ApiError(response.status, error);
    },
    onSuccess: () => {
      queryClient.setQueryData(vacationKey, null);
      return Promise.all([todayKey, plantsKey].map((queryKey) => queryClient.invalidateQueries({ queryKey })));
    },
  });
}
