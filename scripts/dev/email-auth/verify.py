#!/usr/bin/env python3
"""HTTP/SMTP smoke test for ONLY the fixed loopback fixture in this directory.
No test bypass is added to the service. CAPTCHA proof is seeded into disposable
Redis; browser visual CAPTCHA acceptance is verified separately.
"""
import hashlib,hmac,json,re,secrets,socket,time,urllib.request,urllib.error
BASE='http://127.0.0.1:58081/api/v1/auth/'
GATE='http://127.0.0.1:58080'
REDIS_PORT=56379
MAILPIT_PORT=58025
SECRET=b'isolated-email-auth-fixture-signing-key-not-production'
def digest(v):return hmac.new(SECRET,v.encode(),hashlib.sha256).hexdigest()
def redis(*parts):
    data=b'*'+str(len(parts)).encode()+b'\r\n'
    for p in parts:
        p=str(p).encode();data+=b'$'+str(len(p)).encode()+b'\r\n'+p+b'\r\n'
    with socket.create_connection(('127.0.0.1',REDIS_PORT),timeout=5) as s:
        s.sendall(data);result=s.recv(4096)
        assert not result.startswith(b'-'),result
        return result
def proof():
    ident=secrets.token_hex(24);code='48261'
    redis('SET','identity:captcha:'+digest(ident),digest(ident+':'+code),'EX',180)
    return dict(captchaId=ident,captchaCode=code)
def request(url,body=None,token=None,method=None):
    headers={'Content-Type':'application/json'}
    if token:headers['Authorization']='Bearer '+token
    req=urllib.request.Request(url,method=method,data=json.dumps(body).encode() if body is not None else None,headers=headers)
    try:
        with urllib.request.urlopen(req,timeout=25) as r:return r.status,json.load(r)
    except urllib.error.HTTPError as e:
        raw=e.read()
        try:return e.code,json.loads(raw)
        except ValueError:return e.code,{}
def post(path,body):return request(BASE+path,{**body,**proof()})[1]
def ok(result):
    assert result.get('code')==0, (result.get('code'),result.get('message'))
    return result.get('data',{})
def code_from_mail(email):
    for _ in range(30):
        messages=request(f'http://127.0.0.1:{MAILPIT_PORT}/api/v1/messages')[1]['messages']
        for m in messages:
            if any(x['Address']==email for x in m['To']):
                mail=request(f'http://127.0.0.1:{MAILPIT_PORT}/api/v1/message/'+m['ID'])[1]
                return re.search(r'验证码为 (\d{6})',mail['Text']).group(1)
        time.sleep(.1)
    raise AssertionError('SMTP message missing')

if __name__ == '__main__':
    name='httpqa'+secrets.token_hex(6);email=name+'@example.test';password=secrets.token_urlsafe(24)
    ok(request(BASE+'options')[1]);bad=post('admin/login',dict(account=name,password='1234'));assert bad['code']!=0
    ok(post('email/code',dict(email=email,purpose='register',domain='user')))
    code=code_from_mail(email)
    registration=ok(post('email/register',dict(email=email,username=name,password=password,code=code,agreementVersion='2026-09-15',registrationMode='loginRequired')))
    assert registration == {'registered':True}
    result=ok(post('login',dict(account=name.upper(),password=password)))
    assert result['userInfo']['firstLogin'] and result['userInfo']['nickname'] != name
    access,refresh=result['accessToken'],result['refreshToken']
    ok(request(BASE+'refresh',dict(refreshToken=refresh))[1])
    assert post('email/register',dict(email=email,username=name,password=password,code=code,agreementVersion='2026-09-15'))['code']!=0
    second=ok(post('login',dict(account=email,password=password)))
    assert not second['userInfo'].get('firstLogin')
    profile_url=GATE+'/api/v1/users/profile'
    account_url=GATE+'/api/v1/auth/account'
    change_url=GATE+'/api/v1/auth/password/change'
    assert request(account_url)[1].get('code')!=0
    profile=ok(request(profile_url,token=access)[1])
    assert 'userId' not in profile and profile['nickname']==result['userInfo']['nickname']
    assert ok(request(profile_url,{'nickname':'山中听泉'},access,'PUT')[1])['nickname']=='山中听泉'
    account=ok(request(account_url,token=access)[1])
    assert account == {'username':name,'usernameChangeDays':30,'emailVerified':True}
    assert request(account_url+'/username',{'username':'bad_name'},access)[1]['code']!=0
    updated=ok(request(account_url+'/username',{'username':name+'ok'},access)[1])
    assert updated['username']==name+'ok' and updated['nextUsernameChangeAt']
    assert request(account_url+'/username',{'username':name},access)[1]['code']!=0
    assert post('login',dict(account=name,password=password))['code']!=0
    name=updated['username']
    after=ok(post('login',dict(account=name,password=password)))
    assert after['userInfo']['nickname']=='山中听泉'
    assert request(change_url,{'currentPassword':'wrong','newPassword':password},access)[1]['code']!=0
    new='Fixture-updated-'+secrets.token_hex(8)
    ok(request(change_url,{'currentPassword':password,'newPassword':new},access)[1])
    assert request(BASE+'refresh',dict(refreshToken=second['refreshToken']))[1]['code']!=0
    assert request(account_url,token=access)[1]['code']==40105
    assert post('login',dict(account=name,password=password))['code']!=0
    password=new
    changed=ok(post('login',dict(account=name,password=password)))
    access,refresh=changed['accessToken'],changed['refreshToken']
    assert post('login',dict(account=name,password='1234'))['code']!=0
    # Clear only this generated fixture email cooldown to avoid a one-minute test sleep.
    redis('DEL','identity:limit:email-minute:'+digest(email))
    ok(post('email/code',dict(email=email,purpose='reset',domain='user')))
    code=code_from_mail(email);next_password=secrets.token_urlsafe(24)
    ok(post('password/reset',dict(email=email,password=next_password,code=code,domain='user')))
    assert request(profile_url,token=access)[1].get('code')==40105, 'reset did not revoke the session'
    assert request(BASE+'refresh',dict(refreshToken=refresh))[1]['code']!=0
    assert post('login',dict(account=name,password=password))['code']!=0
    session=ok(post('login',dict(account=name,password=next_password)))
    ok(request(BASE+'logout',dict(accessToken=session['accessToken']))[1])
    assert request(BASE+'refresh',dict(refreshToken=session['refreshToken']))[1]['code']!=0
    print(json.dumps(dict(passed=True,checks=['registration then first login','random and edited nickname','profile privacy','rename and cooldown','current password change','SMTP registration','email and username login','demo password rejected','OTP replay rejected','gateway access revocation','refresh revocation','password reset','logout']),ensure_ascii=False))
