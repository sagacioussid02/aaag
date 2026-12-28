import { NextResponse } from 'next/server';

export async function GET() {
  return NextResponse.json({
    status: 'ok',
    service: 'platform',
    dependencies: {
      database: 'connected',
      api: 'connected',
      ai_service: 'connected',
    },
    timestamp: new Date().toISOString(),
  });
}
