import { listStudentExams } from "@cendekia/api-client/exam";
import { queryOptions } from "@tanstack/react-query";

/** Asks again while the page is open, so extra time and a mark appear without a reload. */
const askAgain = 30_000;

/** The exams on screen of a student. Nothing about them may stay in the browser's cache. */
export const studentExamsQuery = (child: string) =>
  queryOptions({
    queryKey: ["family-portal", "child", child, "exams"],
    queryFn: async () => {
      const result = await listStudentExams({
        cache: "no-store",
        headers: { "X-Child-ID": child },
      });
      if (result.status !== 200) throw new Error("listStudentExams");
      return result.data;
    },
    refetchInterval: askAgain,
  });
