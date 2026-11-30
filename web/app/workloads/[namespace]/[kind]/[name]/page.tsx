import { WorkloadDetailView } from "@/components/workloads/WorkloadDetailView";

export default async function WorkloadDetailPage({
  params,
}: {
  params: Promise<{ namespace: string; kind: string; name: string }>;
}) {
  const { namespace, kind, name } = await params;
  return (
    <WorkloadDetailView
      namespace={decodeURIComponent(namespace)}
      kind={decodeURIComponent(kind)}
      name={decodeURIComponent(name)}
    />
  );
}

