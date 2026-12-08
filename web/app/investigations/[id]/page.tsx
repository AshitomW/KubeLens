import { InvestigationDetailView } from "@/components/investigations/InvestigationDetailView";

export default async function InvestigationDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <InvestigationDetailView id={decodeURIComponent(id)} />;
}

