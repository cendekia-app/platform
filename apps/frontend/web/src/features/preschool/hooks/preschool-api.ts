import {
  type ClassDiary,
  type ClassDiaryForm,
  type ClassGate,
  type ClassObservations,
  type CollectorPermit,
  type CollectorPermitForm,
  createCollectorPermit,
  createObservation,
  discardObservation,
  type GateRecord,
  getClassDiary,
  getClassGate,
  getClassObservations,
  listCollectors,
  listPreschoolClasses,
  listStudentObservations,
  type Observation,
  type ObservationForm,
  type ObservationText,
  type PickupForm,
  type PreschoolClasses,
  recordArrivals,
  recordPickup,
  saveClassDiary,
  type StudentCollectors,
  type StudentObservations,
  updateObservation,
  voidGateRecord,
  withdrawCollectorPermit,
} from "@cendekia/api-client/preschool";

import { json, ok } from "~/api/desk-requests";
import { uncachedJson, idempotentJson, jsonAtVersion } from "~/api/unit-requests";

export const keys = {
  classes: (unit: string) => ["preschool", unit, "classes"],
  gate: (unit: string, group: string, day: string) => ["preschool", unit, "gate", group, day],
  collectors: (unit: string, child: string) => ["preschool", unit, "collectors", child],
  diary: (unit: string, group: string, day: string) => ["preschool", unit, "diary", group, day],
  growth: (unit: string) => ["preschool", unit, "observations"],
  classGrowth: (unit: string, group: string, semester: string) => [
    ...keys.growth(unit),
    group,
    semester,
  ],
  childGrowth: (unit: string, child: string, semester: string) => [
    ...keys.growth(unit),
    "child",
    child,
    semester,
  ],
};

export const preschoolApi = {
  classes: (unit: string) => ok<PreschoolClasses>(listPreschoolClasses(uncachedJson(unit))),
  gate: (unit: string, group: string, day: string) =>
    ok<ClassGate>(getClassGate(group, { day }, uncachedJson(unit))),
  arrive: (unit: string, key: string, group: string, children: string[]) =>
    recordArrivals({ classGroupId: group, studentIds: children }, idempotentJson(unit, key)),
  handOver: (unit: string, key: string, pickup: PickupForm) =>
    ok<GateRecord>(recordPickup(pickup, idempotentJson(unit, key))),
  void: (unit: string, record: string, reason: string) =>
    voidGateRecord(record, { reason }, json(unit)),
  collectors: (unit: string, child: string) =>
    ok<StudentCollectors>(listCollectors(child, uncachedJson(unit))),
  allow: (unit: string, key: string, child: string, permit: CollectorPermitForm) =>
    ok<CollectorPermit>(createCollectorPermit(child, permit, idempotentJson(unit, key))),
  stop: (unit: string, permit: string) => withdrawCollectorPermit(permit, json(unit)),
  diary: (unit: string, group: string, day: string) =>
    ok<ClassDiary>(getClassDiary(group, { day }, uncachedJson(unit))),
  saveDiary: (unit: string, diary: ClassDiary, form: ClassDiaryForm) =>
    ok<ClassDiary>(
      saveClassDiary(
        diary.classGroupId,
        form,
        { day: diary.day },
        jsonAtVersion(unit, diary.version),
      ),
    ),
  classGrowth: (unit: string, group: string, semester: string) =>
    ok<ClassObservations>(
      getClassObservations(group, { semesterId: semester }, uncachedJson(unit)),
    ),
  childGrowth: (unit: string, child: string, semester: string) =>
    ok<StudentObservations>(
      listStudentObservations(child, { semesterId: semester }, uncachedJson(unit)),
    ),
  observe: (unit: string, key: string, observation: ObservationForm) =>
    ok<Observation>(createObservation(observation, idempotentJson(unit, key))),
  revise: (unit: string, { id, version }: Observation, text: ObservationText) =>
    ok<Observation>(updateObservation(id, text, jsonAtVersion(unit, version))),
  discard: (unit: string, { id, version }: Observation) =>
    discardObservation(id, jsonAtVersion(unit, version)),
};
