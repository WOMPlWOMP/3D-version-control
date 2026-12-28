#include <WinSock2.h>
#include <WS2tcpip.h>
#include <ws2def.h>
#include <iostream> 
#include <vector>
#include <string>

#pragma comment(lib, "Ws2_32.lib")

#define PORT "90"
#define DEFAULT_BUFLEN 512

using namespace std;

struct Headers{
    string ContentType;
    float ContentLength;
};

struct Coordinate3D {
    float x, y, z;
};

struct Coordinate2D {
    float x, y;
};

struct FaceData {
    Coordinate3D v, vn;
    Coordinate2D vt;
};

struct Face {
    FaceData a, b, c, d;
};

struct OBJ {
    vector<Coordinate3D> vertex;
    vector<Coordinate3D> vertexNormal;
    vector<Coordinate2D> vertexTexture;
    vector<Face> faces;
};

void saveCoordinate3D(string str, int &i, Coordinate3D &v) {
    int idx = 0;
    char c[64];
    int pos = 0;

    i++;
    while (i < str.length()){
        if (str[i] == '\n'){
            v.z = stof(c);
            break;
        }

        if (str[i] == ' '){
            switch (pos)
            {
            case 0:
                v.x = stof(c);
                break;
            case 1:
                v.y = stof(c);
                break;
            }

            memset(c, '\0', sizeof(c));
            idx = 0;
            pos++;
        }
        else {
            c[idx] = str[i],
            idx++;
        }

        i++;
    }
};

void saveCoordinate2D(string str, int &i, Coordinate2D &t){
    int idx = 0;
    char c[64];

    i++;
    while (i < str.length()){
        if (str[i] == '\n'){
            t.y = stof(c);
            break;
        }

        if (str[i] == ' '){
            t.y = stof(c);

            memset(c, '\0', sizeof(c));
            idx = 0;
        }
        else {
            c[idx] = str[i],
            idx++;
        }

        i++;
    }
}

FaceData assembleFaceData(OBJ &obj, string str, int &i){
    FaceData fd;
    int idx = 0;
    char c[64];
    int pos = 0;

    while (i < str.length()){
        if (str[i] == ' ' || str[i] == '\n'){
            fd.vt = obj.vertexTexture[stof(c) + 1];
            break;
        }

        if (str[i] == '/'){
            switch (pos)
            {
            case 0:
                fd.v = obj.vertex[stof(c) + 1];
                break;
            case 1:
                fd.vn = obj.vertexNormal[stof(c) + 1];
                break;
            }

            memset(c, '\0', sizeof(c));
            idx = 0;
            pos++;
        }
        else {
            c[idx] = str[i];
            idx++;
        }

        i++;
    }

    return fd;
}

int sendResponse(SOCKET ListenSocket, SOCKET ClientSocket, char* res, int buflen){
    int iSendResult = send(ClientSocket, res, buflen, 0);
    if (iSendResult == SOCKET_ERROR){
        printf("send failed: %d\n", WSAGetLastError());
        closesocket(ClientSocket);
        closesocket(ListenSocket);
        WSACleanup();
        return 1;
    }

    return iSendResult;
}

int main(){
    WSADATA wsadata;
    struct addrinfo *result = NULL, hints;
    int iResult;
    char recvbuf[DEFAULT_BUFLEN];
    int recvbuflen = DEFAULT_BUFLEN;

    printf("Server starting on port %s\n", PORT);

    iResult = WSAStartup(MAKEWORD(2, 2), &wsadata);
    if (iResult != 0) {
        printf("WSAStartup failed: %d\n", iResult);
        return 1;
    }

    ZeroMemory(&hints, sizeof (hints));
    hints.ai_family = AF_INET;
    hints.ai_socktype = SOCK_STREAM;
    hints.ai_protocol = IPPROTO_TCP;
    hints.ai_flags = AI_PASSIVE;

    iResult = getaddrinfo(NULL, PORT, &hints, &result);
    if (iResult != 0) {
        printf("getaddrifo failed: %d\n", iResult);
        WSACleanup();
        return 1;
    }

    SOCKET ListenSocket = INVALID_SOCKET;

    ListenSocket = socket(result->ai_family, result->ai_socktype, result->ai_protocol);
    if (ListenSocket == INVALID_SOCKET) {
        printf("Error at socket(): %d\n", WSAGetLastError());
        freeaddrinfo(result);
        WSACleanup();
        return 1;
    }

    iResult = bind(ListenSocket, result->ai_addr, (int)result->ai_addrlen);
    if (iResult == SOCKET_ERROR) {
        printf("bind failed with error: %d\n", WSAGetLastError());
        freeaddrinfo(result);
        closesocket(ListenSocket);
        WSACleanup();
        return 1;
    }

    if (listen(ListenSocket, SOMAXCONN) == SOCKET_ERROR){
        printf("listen failed with error: %d\n", WSAGetLastError());
        closesocket(ListenSocket);
        WSACleanup();
        return 1;
    }

    SOCKET ClientSocket = INVALID_SOCKET;

    ClientSocket = accept(ListenSocket, NULL, NULL);
    if (ClientSocket == INVALID_SOCKET) {
        printf("accept failed: %d\n", WSAGetLastError());
        closesocket(ListenSocket);
        WSACleanup();
        return 1;
    }

    while (ClientSocket != INVALID_SOCKET){
        bool checkedHeaders = false;
        int headerSize = 0;
        int bodySize = 0;
        vector<string> packets;
        
        vector<string> v;
        Headers headers;

        int iSendResult = 0;
        do
        {
            iResult = recv(ClientSocket, recvbuf, recvbuflen, 0);
            if (iResult > 0) {
                if (!checkedHeaders) {
                    char c[128];
                    int idx = 0;

                    int i = 0;
                    while(i < iResult){
                        if (recvbuf[i] == '\n'){
                            if(c[0] == '\0') break;
                            v.push_back(c);
                            memset(c, '\0', sizeof(c));
                            idx = 0;
                        }
                        else if (recvbuf[i] == '\r'){
                            i++;
                            continue;
                        }
                        else{
                            c[idx] = recvbuf[i];
                            idx++;
                        }

                        if (idx >= size(c)){
                            char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";

                            iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                        }
    
                        i++;
                    }

                    headerSize = i + 1;

                    if (v.size() == 0) {
                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";

                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                    }
                    
                    if (iSendResult != 0) {
                        break;
                    }

                    int pos = 0;
                    string curr = v[0] + " ";
                    string str = "";

                    i = 0;
                    while (i < curr.length() && iSendResult == 0)
                    {
                        if (curr[i] == ' '){
                            switch (pos)
                            {
                                case 0:
                                    if (str != "POST") {
                                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";

                                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                                    }
                                    
                                    break;
                                case 1:
                                    if (str != "/"){
                                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";
                                        
                                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                                    }
                                    break;
                                case 2:
                                    if (str != "HTTP/1.1"){
                                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";
                                        
                                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                                    }
                                    break;
                            }
                            
                            str = "";
                            pos++;
                        }
                        else {
                            str += curr[i];
                        }

                        i++;
                    }
                    
                    if (pos != 3 && iSendResult == 0) {
                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";
                        
                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                    }

                    if (iSendResult != 0){
                        break;
                    }

                    headers.ContentLength = -1;

                    i = 1;
                    while (i < v.size()){
                        curr = v[i];
                        int length = curr.length();
                        string key = "";
                        string value = "";

                        int j = 0;
                        while(j < length && curr[j] != ':'){
                            key += curr[j];
                            j++;
                        }

                        if (j + 2 > length) {
                            break;
                        }

                        j += 2;
                        while(j < length){
                            value += curr[j];
                            j++;
                        }

                        if (key == "Content-Length") {
                            headers.ContentLength = atoi(value.c_str());
                        }

                        if (key == "Content-Type") {
                            headers.ContentType = value;
                        }
                        i++;
                    }

                    if (headers.ContentLength == -1 || headers.ContentType == "") {
                        char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";

                        iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                        break;
                    }
                    
                    // if (headers.ContentType != "model/obj"){
                    //     char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";
                        
                    //     iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                    //     break;
                    // }
                    
                    checkedHeaders = true;
                }

                if (iSendResult != 0) {
                    break;
                }

                string str = "";
                int i = headerSize;
                while (i < iResult){
                    str += recvbuf[i];
                    
                    i++;
                }

                packets.push_back(str);
                headerSize = 0;
                bodySize += str.length();

                if (bodySize > headers.ContentLength){
                    char res[64] = "HTTP/1.1 400 Bad Request\r\nContent-length: 0\r\n\r\n";
                        
                    iSendResult = sendResponse(ListenSocket, ClientSocket, res, sizeof(res) - 1);
                    break;
                }

                if (bodySize == headers.ContentLength) {
                    string str = "";

                    int i = 0;
                    while (i < packets.size()){
                        str += packets[i];
                        i++;
                    }

                    OBJ obj;

                    i = 0;
                    while (i < str.length())
                    {
                        string curr = "";
                        while (i < str.length()){
                            if (str[i] == ' ') break;
                            curr += str[i];
                            i++;
                        }
                        
                        if (curr == "v"){
                            Coordinate3D v;
                            saveCoordinate3D(str, i, v);
                            obj.vertex.push_back(v);
                        }
                        else if (curr == "vn") {
                            Coordinate3D v;
                            saveCoordinate3D(str, i, v);
                            obj.vertexNormal.push_back(v);
                        }
                        else if (curr == "vt"){
                            Coordinate2D t;
                            saveCoordinate2D(str, i, t);
                            obj.vertexTexture.push_back(t);
                        }
                        else if (curr == "f"){
                            Face f;

                            int j = 0;
                            while (j < 4)
                            {
                                i++;
                                FaceData fc = assembleFaceData(obj, str, i);
                                switch (j)
                                {
                                case 0:
                                    f.a = fc;
                                    break;
                                case 1:
                                    f.b = fc;
                                    break;
                                case 2:
                                    f.c = fc;
                                    break;
                                case 3:
                                    f.d = fc;
                                    break;
                                }

                                j++;
                            }

                            obj.faces.push_back(f);
                        }
                        else {
                            while (i < str.length()){
                                if (str[i] == '\n') break;
                                i++;
                            }
                        }

                        i++;
                    }

                    printf("done");
                }
            }
            else if (iResult == 0) {
                printf("Connection closing...\n");
            }
            else {
                printf("recv failed: %d\n", WSAGetLastError());
                closesocket(ClientSocket);
                closesocket(ListenSocket);
                WSACleanup();
                return 1;
            }
            
        } while (iResult > 0);

        iResult = shutdown(ClientSocket, SD_SEND);
        if (iResult == SOCKET_ERROR) {
            printf("shutdown failed with error: %d\n", WSAGetLastError());
            closesocket(ClientSocket);
            closesocket(ListenSocket);
            WSACleanup();
            return 1;
        }

        closesocket(ClientSocket);
        ClientSocket = INVALID_SOCKET;

        ClientSocket = accept(ListenSocket, NULL, NULL);
        if (ClientSocket == INVALID_SOCKET) {
            printf("accept failed: %d\n", WSAGetLastError());
            closesocket(ListenSocket);
            WSACleanup();
            return 1;
        }
    }

    closesocket(ListenSocket);
    WSACleanup();

    return 0;
}