import { NodeDetailView } from "@/components/nodes/NodeDetailView";

export default async function NodeDetailPage({
  params,
}: {
  params: Promise<{ name: string }>;
}) {
  const { name } = await params;
  return <NodeDetailView name={decodeURIComponent(name)} />;
}

