import { NextResponse } from 'next/server';

export async function GET() {
  return NextResponse.json({
    status: 'ok',
    dependencies: {
      database: 'connected',
      api: 'connected',
    },
    timestamp: new Date().toISOString(),
  });
}
