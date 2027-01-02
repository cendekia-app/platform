import type { Syahadah } from "@cendekia/api-client/tahfizh";

export type SyahadahRepository = {
  review(unit: string, exam: string): Promise<Syahadah>;
  find(unit: string, number: string): Promise<Syahadah>;
  issue(unit: string, exam: string, review: string, key: string): Promise<Syahadah>;
  cancel(unit: string, id: string, reason: string, key: string): Promise<void>;
  child(child: string, exam: string): Promise<Syahadah>;
};
