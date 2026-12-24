import { CalendarPage } from "~/features/calendar";
import { useCanAct, useCanDecide, useIsOffered, useScopeUnit } from "~/features/shell";

/** One calendar behind two doors: Beranda for everyone, and the school's own settings. */
export function CalendarRoute() {
  const unit = useScopeUnit();
  const setsPolicies = useCanAct("/configuration/policies", "setting.policy.propose");
  const keepsRegister = useIsOffered("/attendance/students");
  const can = {
    // The principal reads this page in Pantau and still writes what the school plans.
    write: useCanDecide("/institution/school-calendar", "roster.school_event.create"),
    holidays: setsPolicies && keepsRegister,
  };
  return <CalendarPage key={unit} unit={unit} can={can} />;
}
