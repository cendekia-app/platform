import type { AffairsClass, AffairsPupil } from "@cendekia/api-client/affairs";
import { useQuery } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

import { keys } from "./affairs-api";

const noClasses: AffairsClass[] = [];
const noPupils: AffairsPupil[] = [];

/** The classes of this school year and the pupils of the chosen one. */
export function usePupils(unit: string, classId: string) {
  const { affairs } = useRepositories();
  const classes = useQuery({
    queryKey: keys.pupils(unit),
    queryFn: () => affairs.pupils(unit),
  });
  const pupils = useQuery({
    queryKey: keys.pupils(unit, classId),
    queryFn: () => affairs.pupils(unit, classId),
    enabled: classId !== "",
  });
  return {
    classes: classes.data?.classes ?? noClasses,
    pupils: pupils.data?.pupils ?? noPupils,
    failure: classes.error ?? pupils.error,
    /** The school year has no class today. */
    none: classes.data?.classes.length === 0,
  };
}
