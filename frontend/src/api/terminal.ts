import { apiFetch } from './client';

type WsTicketResponse = {
  ticket: string;
};

export const fetchWsTicket = async (): Promise<string> => {
  const response = await apiFetch<WsTicketResponse>('/api/v1/auth/ws-ticket', {
    method: 'POST',
  });
  return response.ticket;
};
