import { Suspense } from "react";
import { EventsView } from "@/components/events/EventsView";
import { LoadingRows } from "@/components/shared/DataState";

export default function EventsPage() {
  return (
    <Suspense fallback={<LoadingRows rows={6} />}>
      <EventsView />
    </Suspense>
  );
}

