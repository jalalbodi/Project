import { ScanExperience } from "@/components/scan-experience";

export default async function ScanPage({
  params
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <ScanExperience scanId={id} />;
}
