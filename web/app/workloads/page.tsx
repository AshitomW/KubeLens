import { Suspense } from "react";
import { WorkloadsView } from "@/components/workloads/WorkloadsView";
import { LoadingRows } from "@/components/shared/DataState";

export default function WorkloadsPage() {
  return (
    <Suspense fallback={<LoadingRows rows={6} />}>
      <WorkloadsView />
    </Suspense>
  );
}

