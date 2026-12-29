import {
  chooseOwnSession,
  createSession,
  deleteSession,
  listMySessions,
  listSessions,
  placeApplicants,
  recordStepResult,
  updateSession,
  voidStepResult,
  waiveStep,
  type Application,
  type IntakeSessions,
  type MySessions,
  type NewSession,
  type NewStepResult,
  type OwnApplication,
  type SelectionSession,
  type SessionPlan,
  type StepResult,
} from "@cendekia/api-client/admission";
import { listStaff, type StaffSummary } from "@cendekia/api-client/people";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import { atVersion } from "~/api/unit-requests";

import type { StepKind } from "../model/steps";
import { keys } from "./admission-api";

export const stepKeys = {
  /** Inside the wave, so a change in the wave reads the sessions again. */
  sessions: (unit: string, wave: string) => [...keys.inside(unit, wave), "sessions"],
  mine: (unit: string) => ["admission", unit, "my-sessions"],
  staff: (unit: string) => ["admission", unit, "staff"],
};

/** Sessions of the selection and what came of them (spec 0059 FR-016 to FR-018). */
export const stepsApi = {
  sessions: (unit: string, wave: string) => ok<IntakeSessions>(listSessions(wave, json(unit))),
  mine: async (unit: string) => (await ok<MySessions>(listMySessions(json(unit)))).items,
  create: (unit: string, key: string, wave: string, body: NewSession) =>
    ok<SelectionSession>(
      createSession(wave, body, { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } }),
    ),
  change: (unit: string, session: SelectionSession, body: SessionPlan) =>
    ok<SelectionSession>(updateSession(session.id, body, atVersion(unit, session.version))),
  remove: (unit: string, session: SelectionSession) =>
    deleteSession(session.id, atVersion(unit, session.version)),
  place: (unit: string, session: SelectionSession, applicationIds: string[]) =>
    ok<SelectionSession>(
      placeApplicants(session.id, { applicationIds }, atVersion(unit, session.version)),
    ),
  record: (unit: string, application: string, step: StepKind, body: NewStepResult) =>
    ok<StepResult>(recordStepResult(application, step, body, json(unit))),
  waive: (unit: string, row: Application, step: StepKind, reason: string) =>
    ok<Application>(waiveStep(row.id, step, { reason }, atVersion(unit, row.version))),
  takeBack: (unit: string, row: Application, step: StepKind) =>
    ok<Application>(voidStepResult(row.id, step, atVersion(unit, row.version))),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
  /** The family picks its own day with its code. */
  choose: (code: string, step: StepKind, sessionId: string) =>
    ok<OwnApplication>(
      chooseOwnSession(
        step,
        { sessionId },
        { cache: "no-store", headers: { "X-Application-Code": code } },
      ),
    ),
};
