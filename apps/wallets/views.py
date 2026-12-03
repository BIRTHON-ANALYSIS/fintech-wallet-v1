from django.shortcuts import render

# Create your views here.

from rest_framework import status
from rest_framework.permissions import IsAuthenticated
from rest_framework.response import Response
from rest_framework.views import APIView

from .models import WalletProvisioning
from .provisioning import provision_wallet_for_user


class WalletProvisioningView(APIView):

    permission_classes = [IsAuthenticated]

    def post(self, request):

        currency = request.data.get("currency", "NGN")

        if not isinstance(currency, str):

            return Response(
                {"detail": "Currency must be a string."},
                status=status.HTTP_400_BAD_REQUEST,
            )

        currency = currency.upper()

        allowed_currencies = {
            choice[0]
            for choice in WalletProvisioning.Currency.choices
        }

        if currency not in allowed_currencies:

            return Response(
                {"detail": "Unsupported currency."},
                status=status.HTTP_400_BAD_REQUEST,
            )

        record = provision_wallet_for_user(
            user=request.user,
            currency=currency,
        )

        if record.status == WalletProvisioning.Status.ACTIVE:

            return Response(
                {
                    "message": "Wallet is ready.",
                    "wallet": {
                        "id": record.go_wallet_id,
                        "currency": record.currency,
                        "status": record.status,
                    },
                },
                status=status.HTTP_200_OK,
            )

        return Response(
            {
                "message": "Wallet provisioning has not completed.",
                "status": record.status,
                "retry_available": True,
            },
            status=status.HTTP_503_SERVICE_UNAVAILABLE,
        )
